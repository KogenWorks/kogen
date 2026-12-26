package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-build/build"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/antigravity"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-setup/generate"
	"github.com/KogenAI/kogen-setup/setup"
	"github.com/KogenAI/kogen-shaping/shape"
	"github.com/KogenAI/kogen-verification/verify"
)

// engineJob is an Intent command or init after the command line and the caller's files were
// checked: the project, the request text and where it came from, the Build's diagnostic data.
type engineJob struct {
	output          string // intent recover --output
	inv             *invocation
	root            string // the installation root
	project         string
	request         string
	dispatchRequest string
	requestPath     string // empty when the request came from stdin
	diagnostic      *build.Diagnostic
}

// externalExecutor is the program's external build executors (docs/configuration.md):
// Antigravity uses the installed agy. Claude Code uses kogen-executor's adapter on Kogen's own runtime
// and the saved token, with the daily update check and this binary's hidden hook subcommand as its
// write-prevention hook. Any other executor name is refused when the configuration is read.
func externalExecutor(role project.Role) (executor.Executor, error) {
	if role.Executor == project.ExecutorAntigravity {
		return antigravity.New(), nil
	}
	if role.Executor != project.ExecutorClaudeCode {
		return nil, executor.Fail(executor.ReasonUnavailable, "executor "+role.Executor+" is not available in this program")
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, executor.Fail(executor.ReasonUnavailable, "cannot locate this program for the executor hooks: "+err.Error())
	}
	home, _ := os.UserHomeDir()
	token, _ := provider.ClaudeCodeToken(home)
	return claudecode.New(claudecode.Options{Home: home, HookCommand: []string{exe, claudecode.HookSubcommand}, Token: token, DailyUpdate: true}), nil
}

// runEngine runs the Intent commands and init and returns the exit code.
func runEngine(job engineJob) int {
	inv := job.inv
	jobPath, tokenPath := os.Getenv("KOGEN_KNOWLEDGE_JOB"), os.Getenv("KOGEN_STUDIO_TOKEN_FILE")
	os.Unsetenv("KOGEN_KNOWLEDGE_JOB")
	os.Unsetenv("KOGEN_STUDIO_TOKEN_FILE")
	// The request Intent opt-in reaches only intent shape, through its session's environment:
	// no other session has it, and no project command of another command inherits it.
	if inv.command != "shape" {
		os.Unsetenv("KOGEN_SHAPE_REQUEST_INTENT")
	}
	s := sys.New()
	os.Unsetenv("KOGEN_SHAPE_REQUEST_INTENT")
	if inv.command == "generate" {
		s.Stdout = s.Stderr
		s.Debug("kogen " + inv.command + " in " + s.Cwd)
		stop := s.WatchSignals()
		defer stop()
		defer func() { sys.Terminate(s.Groups()) }()
		code, genPath, err := generate.GenerateWith(s, inv.stack, inv.app, inv.dir, inv.menu, generate.Options{
			StartingPoint: inv.startingPoint,
			ExtraFlags:    inv.extraFlags,
		})
		if err != nil {
			if ie := s.Err(); ie != nil && errors.Is(err, context.Canceled) {
				err = ie
			}
			if code == 0 {
				code = 1
			}
			var ie *sys.Interrupted
			if errors.As(err, &ie) {
				code = ie.ExitCode()
			}
		}
		return printGenerateResult(code, genPath, err)
	}
	s.Stdout = seenWriter{s.Stdout}
	s.Debug("kogen " + inv.command + " in " + s.Cwd)
	stop := s.WatchSignals()
	defer stop()
	// Nothing a command started outlives the invocation: stop every command group (LOOP-5).
	defer func() { sys.Terminate(s.Groups()) }()
	finish, knowledgeErr := prepareKnowledge(s.Context(), &job, jobPath, tokenPath)
	if knowledgeErr != nil {
		return exitFor(sys.Fail("knowledge", "unavailable", knowledgeErr.Error(), 3))
	}
	tools := verify.ToolsFromInstall(job.root)
	version := versionLine(job.root)
	client := provider.NewClient(version)
	var code int
	var err error
	var receipts claudeCodeReceipts
	if inv.command == "build" || inv.command == "resume" || inv.command == "resume-corrected" {
		// The Build's commands run with one fixed noninteractive default (docs/configuration.md).
		s.Env = noninteractiveBuildEnv(s.Env)
		defer func() {
			if err := receipts.stamp(job.project); err != nil {
				fmt.Fprintf(os.Stderr, "kogen: %v\n", err)
			}
		}()
	}
	switch inv.command {
	case "init":
		code, err = setup.Init(s.Context(), s, setup.InitInput{Client: client, Tools: tools, KogenVersion: version})
		if err == nil && code == 0 {
			printReadiness(s, job.root, s.Cwd)
		}
	case "shape":
		code, err = shape.Shape(s.Context(), s, shape.ShapeInput{Project: job.project, Slug: inv.slug, Revise: inv.hash,
			DispatchRequest: job.dispatchRequest, Request: job.request, RequestPath: job.requestPath, Tools: tools, InstallRoot: job.root, Client: client, External: externalExecutor, KogenVersion: version})
	case "check-request":
		var result shape.RequestTextResult
		result, err = shape.CheckRequestText(s.Context(), s, shape.RequestTextInput{Project: job.project, Request: job.request, Client: client, External: externalExecutor})
		if err == nil {
			code = printRequestCheck(s.Stdout, result, inv.json)
		}
	case "recheck":
		code, err = recheck(s.Context(), s, job.project, inv.slug, inv.hash, version)
	case "approve":
		code, err = shape.Approve(s.Context(), s, shape.ApproveInput{Project: job.project, Slug: inv.slug,
			Hash: inv.hash, By: inv.by, Tools: tools, KogenVersion: version})
	case "build":
		code, err = build.Build(s.Context(), s, build.Input{Deps: build.Deps{Client: client, Tools: tools, External: receipts.external, KogenVersion: version},
			Project: job.project, Slug: inv.slug, Context: job.diagnostic})
	case "resume":
		code, err = build.Resume(s.Context(), s, build.ResumeInput{Deps: build.Deps{Client: client, Tools: tools, External: receipts.external, KogenVersion: version},
			Project: job.project, ID: inv.slug})
	case "recover":
		code, err = build.Recover(s.Context(), s, build.RecoverInput{Project: job.project, ID: inv.slug, Output: job.output, KogenVersion: version})
	case "resume-corrected":
		in := build.ResumeInput{Deps: build.Deps{Client: client, Tools: tools, External: receipts.external, KogenVersion: version},
			Project: job.project, ID: inv.slug}
		var plan build.CorrectionPlan
		plan, err = in.PrepareCorrection(s.Context(), s)
		if err == nil {
			canonical, _ := json.Marshal(plan)
			digest := fmt.Sprintf("%x", sha256.Sum256(canonical))
			switch {
			case inv.hash == "":
				// The read-only observe form: the plan as one indented JSON object and its
				// digest as one token outside it. The digest is the SHA-256 of the canonical
				// JSON of the plan (json.Marshal), so a repeat on unchanged state prints it again.
				indented, _ := json.MarshalIndent(plan, "", "  ")
				fmt.Printf("%s\nplan sha256: %s\n", indented, digest)
			case inv.hash != digest:
				err = sys.Fail("candidate", "resume_refused", "Build "+inv.slug+": <plan-sha256> does not match the prepared correction plan; run kogen intent resume-corrected "+inv.slug+" again and use the digest it prints", 1)
			default:
				code, err = in.ExecuteCorrection(s.Context(), s, plan)
			}
		}
	}
	if err != nil {
		// A cancellation that surfaces after the caller interrupted is that interrupt: exit
		// 130/143/129, never an internal error (CLI-5).
		if ie := s.Err(); ie != nil && errors.Is(err, context.Canceled) {
			err = ie
		}
		if inv.command == "resume-corrected" {
			return exitForPrefix(err, "kogen: ")
		}
		return exitFor(err)
	}
	if code == 0 && finish != nil {
		if err := finish(); err != nil {
			return exitFor(sys.Fail("knowledge", "unavailable", err.Error(), 3))
		}
	}
	return code
}

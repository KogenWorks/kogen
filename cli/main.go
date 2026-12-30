// Command kogen is Kogen: one Go program (spec chapter 09). It parses the command line, reads
// the caller's input and runs every command in this process: the read-only commands, sign-in
// with its loopback listener, init, and shaping, approving and building Intents. Project
// commands run through package sys, each in its own process group.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/KogenAI/kogen-build/build"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/sys"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const topPage = `Commands by need:
  Create a new app from a stack menu              kogen generate
  Prepare this Git repository for Kogen           kogen init
  Read checkout-local facts as JSON               kogen context
  See what is built here and what is still open   kogen intent list
  Check a request for contradictions              kogen intent check-request
  Turn a request into an Intent or revise it      kogen intent shape
  Diagnose a retained Shape draft                 kogen intent recheck
  Show the review card or approve an Intent       kogen intent approve
  Check prerequisites before a build              kogen intent preflight
  Build, verify, review and commit an Intent      kogen intent build
  Continue a stopped build in place               kogen intent resume
  Continue a build after a fix made by hand       kogen intent resume-corrected
  Save a protected blocker and clear edits        kogen intent recover
  Inspect evidence of a build                     kogen intent inspect
  Explain local provider token usage              kogen intent usage
  Export a build receipt before cleanup           kogen intent export
  List intent subcommands                         kogen intent
  Sign in to a provider account                   kogen provider login
  Show local logins and compatibility             kogen provider list
  Test a provider connection                      kogen provider test
  Update Kogen's Claude Code                      kogen provider update
  List provider subcommands                       kogen provider
  Print standalone Zsh tab completion             kogen completion zsh
  List completion subcommands                     kogen completion
  Interview to write repo rules in PRINCIPLES.md  kogen help principles
  Show the Kogen version                          kogen version
  Remove the installed Kogen                      kogen uninstall

Run kogen <command> --help for details.
`

const principlesPage = `Interview the person to write PRINCIPLES.md in this repository:

1. Read the README and recent git history.
2. Propose at most three principles for this repository, grounded in what you read.
3. Ask one question at a time: for each principle, ask whether to keep, change or drop it.
4. Write only the kept principles to PRINCIPLES.md in the repository.
5. Commit PRINCIPLES.md only if the person allows it.
`

const intentPage = `Usage: kogen intent <command> <slug> [arguments] [options]

Commands:
  shape <slug> <file|->     Shape an Intent or revise it with --revise (file - reads stdin)
  check-request <file|->    Check a request for contradictions before shaping it (file - reads stdin)
  approve <slug> [<hash>]   Show the review card, or approve the Intent
  build <slug>              Build, verify, review and commit the approved Intent
  recover <build-id> --output <directory>  Preserve a protected blocker and clear implementation only
  resume <build-id>         Continue a stopped Build in this checkout
  resume-corrected <build-id> [<plan-sha256>]  Observe a corrected-candidate continuation, or execute it with its plan digest
  list                     List packages and Build attempts
  usage [run-id]          Explain local retained provider usage
  export <run-id> --output <file>  Export a native run trace before cleanup
  inspect <run-id>         Inspect recorded Build evidence
  preflight <slug>         Observe read-only prerequisites

Options:
  --project <checkout>  Project checkout (default: current directory)
  --by <name>           Approver (default: your Git identity)
  --revise <sha256>     Shape only: revise the exact existing ready package
  --context <file>      Fresh Build diagnostic data only (not resume)
  --output <directory>  Recover only: NEW directory outside the checkout (required)
`

const providerPage = `Usage: kogen provider <command>

Commands:
  login                    On an interactive terminal, ask which account to use and guide the sign-in
  login chatgpt            Sign in with a ChatGPT account
  login supergrok          Sign in with a SuperGrok subscription
  login anthropic          Save your Anthropic API key privately from stdin
  login claude-code        Sign in with Kogen's Claude Code on an interactive terminal; piped input is token storage only
  login openai-compatible  Save a key for an OpenAI-compatible host: its base URL line, then the key line (stdin or terminal)
  list [--json]            Show local logins and official compatibility
  test <provider>          Opt in: send one minimal request to the configured endpoint and record the result

Logins belong to this machine, never to a repo.
`

var pages = map[string]string{"top": topPage, "intent": intentPage, "provider": providerPage}

const (
	defaultGenerateMenu = "https://stack.menu/generators/"
	generateUsage       = "usage: kogen generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]"
)

type generateResult struct {
	Exit  int     `json:"exit"`
	Path  *string `json:"path"`
	Error *string `json:"error"`
}

func printGenerateResult(exit int, path string, err error) int {
	res := generateResult{Exit: exit}
	if path != "" {
		p := path
		res.Path = &p
	}
	if err != nil {
		msg := err.Error()
		res.Error = &msg
	}
	b, _ := json.Marshal(res)
	fmt.Println(string(b))
	return exit
}

// invocation is a parsed command line.
type invocation struct {
	provider      string
	json          bool
	command       string // generate, init, shape, approve, build, login, list, uninstall, version
	slug          string
	file          string
	hash          string
	by            string
	project       string
	context       *string
	output        string
	stack         string
	app           string
	dir           string
	menu          string
	startingPoint int
	extraFlags    []string
}

type usageError struct{ msg, page string }

// spec describes one leaf command: its path, options and positional names.
type spec struct {
	path       string
	command    string
	page       string
	options    []string
	positional []string // required names, e.g. "<slug>"
	optional   int      // number of trailing optional positionals
}

var leaves = map[string]spec{
	"generate":                {path: "generate", command: "generate", page: "generate", options: []string{"menu", "starting-point"}, positional: []string{"<stack>", "<app>", "<dir>"}},
	"init":                    {path: "init", command: "init", page: "top"},
	"uninstall":               {path: "uninstall", command: "uninstall", page: "top"},
	"version":                 {path: "version", command: "version", page: "top"},
	"intent shape":            {path: "intent shape", command: "shape", page: "intent", options: []string{"project", "revise"}, positional: []string{"<slug>", "<file|->"}},
	"intent check-request":    {path: "intent check-request", command: "check-request", page: "intent", options: []string{"project", "json"}, positional: []string{"<file|->"}},
	"intent recheck":          {path: "intent recheck", command: "recheck", page: "intent", options: []string{"project"}, positional: []string{"<slug>", "<gate>"}, optional: 1},
	"intent approve":          {path: "intent approve", command: "approve", page: "intent", options: []string{"project", "by"}, positional: []string{"<slug>", "<hash>"}, optional: 1},
	"intent recover":          {path: "intent recover", command: "recover", page: "intent", options: []string{"project", "output"}, positional: []string{"<build-id>"}},
	"intent resume":           {path: "intent resume", command: "resume", page: "intent", options: []string{"project"}, positional: []string{"<build-id>"}},
	"intent resume-corrected": {path: "intent resume-corrected", command: "resume-corrected", page: "intent", options: []string{"project"}, positional: []string{"<build-id>", "<plan-sha256>"}, optional: 1},
	"intent build":            {path: "intent build", command: "build", page: "intent", options: []string{"project", "context"}, positional: []string{"<slug>"}},
	"provider login":          {path: "provider login", command: "login", page: "provider", positional: []string{"<provider>"}, optional: 1},
	"provider list":           {path: "provider list", command: "list", page: "provider", options: []string{"json"}},
	"provider test":           {path: "provider test", command: "test", page: "provider", positional: []string{"<provider>"}},
	"provider update":         {path: "provider update", command: "update", page: "provider", positional: []string{"<provider>"}},
}

// loginProviders are the names `kogen provider login <provider>` accepts.
var loginProviders = []string{"chatgpt", "supergrok", "anthropic", "claude-code", "openai-compatible", "messages-compatible"}

var hashRe = regexp.MustCompile(`^[0-9a-f]{6,64}$`)
var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// parse returns the invocation, or a help page to print (exit 0), or a usage error (CLI-2).
func parse(args []string) (*invocation, string, *usageError) {
	if len(args) == 0 {
		return nil, topPage, nil
	}
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			return nil, topPage, nil
		case "--version":
			return &invocation{command: "version"}, "", nil
		}
	}
	var leaf spec
	var rest []string
	switch args[0] {
	case "help":
		if len(args) == 2 && isHelpFlag(args[1]) {
			return nil, topPage, nil
		}
		if len(args) >= 2 && args[1] == "principles" {
			if len(args) == 2 || (len(args) == 3 && isHelpFlag(args[2])) {
				return nil, principlesPage, nil
			}
			return nil, "", &usageError{fmt.Sprintf("kogen help: unexpected argument '%s'", args[2]), "top"}
		}
		if len(args) > 1 {
			return nil, "", &usageError{fmt.Sprintf("kogen help: unexpected argument '%s'", args[1]), "top"}
		}
		return nil, topPage, nil
	case "intent", "provider":
		group := args[0]
		if len(args) == 1 {
			return nil, pages[group], nil
		}
		if len(args) == 2 && isHelpFlag(args[1]) {
			return nil, commandHelp(group), nil
		}
		l, ok := leaves[group+" "+args[1]]
		if !ok {
			return nil, "", &usageError{fmt.Sprintf("kogen %s: unknown command '%s'", group, args[1]), group}
		}
		leaf, rest = l, args[2:]
	case "generate":
		return parseGenerate(args[1:])
	case "init", "uninstall", "version":
		leaf, rest = leaves[args[0]], args[1:]
	default:
		return nil, "", &usageError{fmt.Sprintf("kogen: unknown command '%s'", args[0]), "top"}
	}

	fail := func(format string, a ...any) (*invocation, string, *usageError) {
		return nil, "", &usageError{fmt.Sprintf("kogen "+leaf.path+": "+format, a...), leaf.page}
	}
	opts := map[string]string{}
	var pos []string
	endOpts := false
	help := false
	for i := 0; i < len(rest); i++ {
		tok := rest[i]
		switch {
		case endOpts || tok == "-" || !strings.HasPrefix(tok, "-"):
			pos = append(pos, tok)
		case tok == "--":
			endOpts = true
		case isHelpFlag(tok):
			help = true
		case !strings.HasPrefix(tok, "--"):
			return fail("unknown option '%s'", tok)
		default:
			name, value, hasValue := strings.Cut(tok[2:], "=")
			if !contains(leaf.options, name) {
				return fail("unknown option '--%s'", name)
			}
			if name == "json" && !hasValue {
				opts[name] = "true"
				continue
			}
			if !hasValue {
				if i+1 >= len(rest) {
					return fail("--%s needs a value", name)
				}
				i++
				value = rest[i]
			}
			if value == "" && (name == "project" || name == "context" || name == "output") {
				return fail("--%s must not be empty", name)
			}
			opts[name] = value
		}
	}
	if help {
		return nil, commandHelp(leaf.path), nil
	}
	if len(pos) < len(leaf.positional)-leaf.optional {
		return fail("missing %s", leaf.positional[len(pos)])
	}
	if len(pos) > len(leaf.positional) {
		return fail("unexpected argument '%s'", pos[len(leaf.positional)])
	}
	inv := &invocation{json: opts["json"] == "true", command: leaf.command, project: opts["project"], by: opts["by"]}
	if value, ok := opts["context"]; ok {
		inv.context = &value
	}
	if leaf.command == "recover" {
		if opts["output"] == "" {
			return fail("missing --output <directory>")
		}
		inv.output = opts["output"]
	}
	switch leaf.command {
	case "login":
		// No provider is the guided form; run refuses it unless both ends are terminals.
		if len(pos) == 1 {
			inv.provider = pos[0]
			if !contains(loginProviders, pos[0]) {
				return fail("unknown provider '%s' (supported: chatgpt, supergrok, anthropic, claude-code, openai-compatible)", pos[0])
			}
		}
	case "test":
		inv.provider = pos[0]
		if pos[0] != testableProvider {
			return fail("unknown provider '%s' (only %s can be tested)", pos[0], testableProvider)
		}
	case "update":
		inv.provider = pos[0]
		if pos[0] != "claude-code" {
			return fail("unknown provider '%s' (only claude-code updates)", pos[0])
		}
	case "check-request":
		inv.file = pos[0]
	case "shape":
		inv.slug, inv.file = pos[0], pos[1]
		if hash, ok := opts["revise"]; ok {
			if len(hash) != 64 || !hashRe.MatchString(hash) {
				return fail("--revise must be 64 lowercase hex characters")
			}
			inv.hash = hash
		}
	case "recheck":
		inv.slug = pos[0]
		inv.hash = "wrong_implementation"
		if len(pos) == 2 {
			inv.hash = pos[1]
		}
	case "build", "resume", "recover":
		inv.slug = pos[0]
	case "resume-corrected":
		inv.slug = pos[0]
		if len(pos) == 2 {
			if len(pos[1]) != 64 || !hashRe.MatchString(pos[1]) {
				return fail("<plan-sha256> must be 64 lowercase hex characters")
			}
			inv.hash = pos[1]
		}
	case "approve":
		inv.slug = pos[0]
		if len(pos) == 2 {
			if !hashRe.MatchString(pos[1]) {
				return fail("<hash> must be 6 to 64 lowercase hex characters")
			}
			inv.hash = pos[1]
		}
	}
	return inv, "", nil
}

func parseGenerate(rest []string) (*invocation, string, *usageError) {
	fail := func(msg string) (*invocation, string, *usageError) {
		return nil, "", &usageError{msg, "generate"}
	}
	menu := defaultGenerateMenu
	startingPoint := 1
	var pos []string
	var extraFlags []string
	help := false
	for i := 0; i < len(rest); i++ {
		tok := rest[i]
		switch {
		case tok == "--":
			extraFlags = append([]string(nil), rest[i+1:]...)
			i = len(rest)
		case isHelpFlag(tok):
			help = true
		case tok == "-" || !strings.HasPrefix(tok, "-"):
			pos = append(pos, tok)
		case !strings.HasPrefix(tok, "--"):
			return fail(generateUsage)
		default:
			name, value, hasValue := strings.Cut(tok[2:], "=")
			if name != "menu" && name != "starting-point" {
				return fail(generateUsage)
			}
			if !hasValue {
				if i+1 >= len(rest) {
					return fail(generateUsage)
				}
				i++
				value = rest[i]
			}
			if value == "" {
				return fail(generateUsage)
			}
			if name == "menu" {
				menu = value
			} else {
				n, err := strconv.Atoi(value)
				if err != nil || n < 1 {
					return fail(generateUsage)
				}
				startingPoint = n
			}
		}
	}
	if help {
		return nil, commandHelp("generate"), nil
	}
	if len(pos) != 3 {
		return fail(generateUsage)
	}
	return &invocation{
		command:       "generate",
		stack:         pos[0],
		app:           pos[1],
		dir:           pos[2],
		menu:          menu,
		startingPoint: startingPoint,
		extraFlags:    extraFlags,
	}, "", nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func isHelpFlag(tok string) bool {
	return tok == "--help" || tok == "-h"
}

func main() {
	// The executor hook runs before anything else: Claude Code starts it for every tool call,
	// so it must be fast and print nothing but its answer.
	if code, ok := executorHook(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); ok {
		os.Exit(code)
	}
	sys.MaybeSupervise(os.Args[1:])
	sys.EnableSupervisor()
	os.Exit(run(os.Args[1:], installRoot))
}

// executorHook is the hidden subcommand Claude Code's hooks run (docs/executor-contract.md).
// handled is false for every other command line.
func executorHook(args []string, stdin io.Reader, stdout, stderr io.Writer) (code int, handled bool) {
	if len(args) == 0 || args[0] != claudecode.HookSubcommand {
		return 0, false
	}
	return claudecode.RunHook(args[1:], stdin, stdout, stderr), true
}

// run is one kogen invocation and returns its exit code. locate finds the installation root
// for the commands that need it.
func run(args []string, locate func() (string, error)) int {
	if handled, code := helpDispatch(args); handled {
		return code
	}
	prepareGitShim()
	if handled, code := localRead(args); handled {
		return code
	}
	inv, page, uerr := parse(args)
	if uerr == nil && inv != nil && inv.command == "login" && inv.provider == "" && !interactiveLogin() {
		uerr = &usageError{"kogen provider login: missing <provider>", "provider"}
	}
	if uerr != nil {
		if uerr.page == "generate" {
			return printGenerateResult(2, "", errors.New(generateUsage))
		}
		fmt.Print(uerr.msg + "\n\n" + pages[uerr.page])
		return 2
	}
	if inv == nil {
		fmt.Print(page)
		return 0
	}
	if inv.command == "generate" {
		return runEngine(engineJob{inv: inv})
	}
	root, err := locate()
	if err != nil {
		return exitFor(err)
	}
	// LOOP-11: project commands get Kogen's own Node (INS-4) and its bundled Cucumber (SET-13).
	if node, err := os.ReadFile(filepath.Join(root, "node-path")); err == nil {
		os.Setenv("KOGEN_NODE", strings.TrimSpace(string(node)))
	}
	os.Setenv("KOGEN_CUCUMBER", filepath.Join(root, "lib", "cucumber", "node_modules"))
	os.Setenv("KOGEN_QUINT", filepath.Join(root, "lib", "quint", "node_modules", "@informalsystems", "quint", "dist", "src", "cli.js"))
	if inv.command == "uninstall" {
		return exitFor(uninstall(root))
	}
	if code, ok := runNative(inv, root); ok {
		return code
	}
	cwd, _ := os.Getwd()
	project := cwd
	if inv.project != "" {
		project = absFrom(cwd, inv.project)
	}
	return withResult(inv, project, func() int { return prepare(inv, root) })
}

// prepare validates what the Intent commands and init need from the command line and the
// caller's files, then runs the command and returns its exit code.
func prepare(inv *invocation, root string) int {
	cwd, err := os.Getwd()
	if err != nil {
		return exitFor(sys.Fail("environment", "cwd_unavailable", err.Error(), 3))
	}
	job := engineJob{inv: inv, root: root}
	originalSlug := inv.slug
	if inv.context != nil {
		job.diagnostic, err = readDiagnostic(cwd, *inv.context)
		if err != nil {
			return exitFor(sys.Fail("intent", "context_unavailable", err.Error(), 2))
		}
	}
	switch inv.command {
	case "shape", "check-request", "approve", "recheck", "build", "resume", "resume-corrected", "recover":
		usesSlug := inv.command != "check-request" && inv.command != "resume" && inv.command != "resume-corrected" && inv.command != "recover"
		if usesSlug {
			if err := validateSlug(inv.slug); err != nil {
				return exitFor(err)
			}
		}
		job.project = cwd
		if inv.project != "" {
			job.project = absFrom(cwd, inv.project)
			if st, err := os.Stat(job.project); err != nil || !st.IsDir() {
				return exitFor(sys.Fail("environment", "project_unavailable", job.project, 3))
			}
		}
		if usesSlug {
			resolve := settleSlug
			if inv.command == "recheck" {
				resolve = lookupSlug
			}
			settled, err := resolve(job.project, inv.slug)
			if err != nil {
				return exitFor(err)
			}
			if settled != inv.slug {
				fmt.Printf("slug %s: using %s\n", inv.slug, settled)
			}
			inv.slug = settled
		}
		if inv.command == "recover" {
			job.output = absFrom(cwd, inv.output)
		}
		if inv.command == "shape" || inv.command == "check-request" {
			if job.request, err = readRequest(cwd, inv.file); err != nil {
				return exitFor(err)
			}
			if inv.file != "-" {
				job.requestPath = absFrom(cwd, inv.file)
			}
		}
	case "init":
		job.project = cwd
	}
	if inv.command == "shape" || inv.command == "check-request" || inv.command == "build" || inv.command == "resume" || inv.command == "resume-corrected" {
		if err := checkSeams(); err != nil {
			return exitFor(err)
		}
	}
	code := runEngine(job)
	if inv.command == "shape" && code == 0 && originalSlug != inv.slug {
		name := filepath.Join(job.project, "features", "steps", ".kogen-slug-identities", inv.slug)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return exitFor(err)
		}
		if err := os.WriteFile(name, []byte(originalSlug), 0644); err != nil {
			return exitFor(err)
		}
	}
	return code
}

func absFrom(cwd, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(cwd, p)
}

// readRequest reads the request (or the answers) from a file or stdin (SHP-1).
func readRequest(cwd, file string) (string, error) {
	name := "stdin"
	var data []byte
	var err error
	if file == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		name = absFrom(cwd, file)
		data, err = os.ReadFile(name)
		if os.IsNotExist(err) {
			return "", sys.Fail("intent", "request_unavailable", name+": not found", 2)
		}
	}
	if err != nil {
		return "", sys.Fail("intent", "request_unavailable", name+": unreadable", 2)
	}
	if strings.TrimSpace(string(data)) == "" {
		return "", sys.Fail("intent", "request_unavailable", name+": empty", 2)
	}
	return string(data), nil
}

var seamRe = regexp.MustCompile(`^http://(127\.0\.0\.1|localhost):[0-9]+$`)

// checkSeams accepts only loopback test URLs (GPT-11).
func checkSeams() error {
	for _, name := range []string{"KOGEN_PROVIDER_URL", "KOGEN_AUTH_URL"} {
		if v, ok := os.LookupEnv(name); ok && !seamRe.MatchString(v) {
			return sys.Fail("environment", "invalid_test_seam", name+" must be http://127.0.0.1:<port> or http://localhost:<port>", 3)
		}
	}
	return nil
}

// installRoot is <prefix>/lib/kogen: the folder holding bin/kogen, found through symlinks (INS-3).
func installRoot() (string, error) {
	self, err := os.Executable()
	if err == nil {
		self, err = filepath.EvalSymlinks(self)
	}
	if err != nil {
		return "", sys.Fail("environment", "installation_damaged", "cannot locate the kogen program: "+err.Error()+"; reinstall Kogen", 3)
	}
	return filepath.Dir(filepath.Dir(self)), nil
}

// uninstall removes <prefix>/lib/kogen and the <prefix>/bin/kogen link (INS-5).
func uninstall(root string) error {
	prefix := filepath.Dir(filepath.Dir(root))
	link := filepath.Join(prefix, "bin", "kogen")
	target, err := filepath.EvalSymlinks(link)
	if filepath.Base(root) != "kogen" || filepath.Base(filepath.Dir(root)) != "lib" || err != nil || target != filepath.Join(root, "bin", "kogen") {
		return sys.Fail("environment", "not_installed", "this kogen runs from "+root+", not from an installation made by install.sh", 3)
	}
	if err := os.Remove(link); err != nil {
		return sys.Fail("environment", "uninstall_failed", err.Error(), 3)
	}
	if err := os.RemoveAll(root); err != nil {
		return sys.Fail("environment", "uninstall_failed", err.Error(), 3)
	}
	fmt.Print("Uninstalled kogen from " + prefix + "\n")
	if err := removeClaudeRuntime(); err != nil {
		return err
	}
	fmt.Print("Kept your ChatGPT, SuperGrok, OpenCode Go, Anthropic, Claude Code and OpenAI-compatible logins; remove it with: rm -f ~/.kogen/credentials/chatgpt.json ~/.kogen/credentials/chatgpt.lock ~/.kogen/host-id ~/.kogen/credentials/supergrok.json ~/.kogen/credentials/supergrok.lock ~/.kogen/credentials/opencode-go.json ~/.kogen/credentials/opencode-go.lock ~/.kogen/credentials/anthropic.json ~/.kogen/credentials/anthropic.lock ~/.kogen/credentials/claude-code.json ~/.kogen/credentials/claude-code.lock ~/.kogen/credentials/openai-compatible.json ~/.kogen/credentials/openai-compatible.lock ~/.kogen/credentials/openai-compatible.connection.json\n")
	return nil
}

// removeClaudeRuntime removes Kogen's own Claude Code folder with everything in it (every
// installed version, the active file and harness.json included). It never
// touches ~/.kogen/credentials, ~/.claude, ~/.claude.json or the user's own Claude Code.
func removeClaudeRuntime() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	dir := claudecode.Root(home)
	if _, err := os.Lstat(dir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return sys.Fail("environment", "uninstall_failed", err.Error(), 3)
	}
	if err := os.RemoveAll(dir); err != nil {
		return sys.Fail("environment", "uninstall_failed", err.Error(), 3)
	}
	fmt.Print("Removed Kogen's Claude Code runtime from " + dir + "\n")
	return nil
}

// validateDiagnostic counts original bytes.
func validateDiagnostic(data []byte) bool {
	return len(data) <= 262144 && utf8.Valid(data) && strings.TrimSpace(string(data)) != ""
}

func readDiagnostic(cwd, file string) (*build.Diagnostic, error) {
	path := absFrom(cwd, file)
	refuse := func(cause string) (*build.Diagnostic, error) {
		return nil, fmt.Errorf("%s: %s", path, cause)
	}
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return refuse("not found")
		}
		return refuse("unreadable")
	}
	if !st.Mode().IsRegular() {
		return refuse("not a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return refuse("unreadable")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 262145))
	if err != nil {
		return refuse("unreadable")
	}
	if !validateDiagnostic(data) {
		switch {
		case len(data) > 262144:
			return refuse("larger than 262144 bytes")
		case !utf8.Valid(data):
			return refuse("not valid UTF-8")
		default:
			return refuse("blank")
		}
	}
	return &build.Diagnostic{Text: string(data), SourcePath: path, SHA256: fmt.Sprintf("%x", sha256.Sum256(data))}, nil
}

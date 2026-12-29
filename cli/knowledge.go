package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/KogenAI/kogen-coordinator/knowledge"
	"github.com/KogenAI/kogen-coordinator/project"
)

// An authenticated dispatcher writes the job outside the checkout. Project
// files never select a Studio endpoint or a credential.
type knowledgeJob struct {
	Root      string            `json:"root"`
	Slug      string            `json:"slug"`
	ID        string            `json:"id"`
	Workspace string            `json:"workspace"`
	Product   string            `json:"product"`
	Repo      string            `json:"repo"`
	Server    string            `json:"server"`
	QueueItem string            `json:"queue_item"`
	Decisions []knowledge.Pin   `json:"decisions"`
	Assets    []knowledge.Asset `json:"assets"`
	Canon     bool              `json:"canon"`
}

type knowledgeReceipt struct {
	Job      string `json:"job_sha256"`
	Digest   string `json:"knowledge_sha256"`
	Task     string `json:"task"`
	Approval string `json:"approval,omitempty"`
}

func externalInput(path, root string) ([]byte, error) {
	if !filepath.IsAbs(path) {
		return nil, errors.New("expected an absolute dispatcher file path")
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, errors.New("dispatcher input unavailable")
	}
	rel, err := filepath.Rel(root, real)
	if err != nil || filepath.IsLocal(rel) {
		return nil, errors.New("dispatcher inputs must be outside the checkout")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("expected an owner-only regular dispatcher file")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("cannot read dispatcher input")
	}
	return b, nil
}

func (r knowledgeReceipt) save(path string) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".receipt-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func knowledgeSlug(job engineJob) (string, error) {
	if job.inv.command != "resume" && job.inv.command != "resume-corrected" {
		return job.inv.slug, nil
	}
	id := job.inv.slug
	if !filepath.IsLocal(id) || filepath.Base(id) != id || id == "." {
		return "", errors.New("invalid checkpoint ID")
	}
	raw, err := os.ReadFile(filepath.Join(job.project, ".kogen/local/runs", id, "checkpoint.json"))
	var cp struct{ State struct{ Slug string } }
	if err != nil || json.Unmarshal(raw, &cp) != nil || cp.State.Slug == "" {
		return "", errors.New("missing knowledge checkpoint identity")
	}
	return cp.State.Slug, nil
}

func validKnowledgeID(s string) bool {
	return filepath.IsLocal(s) && filepath.Base(s) == s && s != "." && !strings.ContainsAny(s, `/\`) && strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}

func prepareKnowledge(ctx context.Context, job *engineJob, path, tokenPath string) (func() error, error) {
	cmd := job.inv.command
	// check-request names no Intent, so no dispatcher knowledge belongs to it.
	if cmd == "init" || cmd == "recover" || cmd == "check-request" {
		return nil, nil
	}
	if path == "" {
		// Existing independently managed plain phase files continue to work.
		if _, err := os.Readlink(filepath.Join(job.project, ".kogen/local/knowledge")); err == nil {
			return nil, errors.New("managed knowledge requires the original KOGEN_KNOWLEDGE_JOB")
		}
		return nil, nil
	}
	root, err := filepath.EvalSymlinks(job.project)
	if err != nil {
		return nil, err
	}
	data, err := externalInput(path, root)
	if err != nil {
		return nil, err
	}
	var in knowledgeJob
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&in) != nil || dec.Decode(new(any)) != io.EOF || !validKnowledgeID(in.ID) || (in.QueueItem != "" && !validKnowledgeID(in.QueueItem)) || (in.Repo != "" && !validKnowledgeID(in.Repo)) || in.Slug == "" || in.Root != root || (!in.Canon && in.Product == "") || ((in.QueueItem != "" || in.Repo != "") && (in.Workspace == "" || in.Product == "" || in.Server == "")) {
		return nil, errors.New("invalid knowledge job or checkout")
	}
	slug, err := knowledgeSlug(*job)
	if err != nil {
		return nil, err
	}
	if in.Slug != slug {
		return nil, errors.New("knowledge job belongs to another Intent")
	}
	req := knowledge.Request{Root: root, RunID: "knowledge-" + in.ID, Workspace: in.Workspace, Product: in.Product, Repo: in.Repo, Server: in.Server, QueueItem: in.QueueItem, Decisions: in.Decisions, Assets: in.Assets}
	if in.Canon {
		req.Canon = "kogen-canon"
	}
	if in.Product != "" {
		tok, err := externalInput(tokenPath, root)
		if err != nil {
			return nil, err
		}
		req.Token = strings.TrimSpace(string(tok))
	}
	receiptPath := path + ".receipt"
	key := fmt.Sprintf("%x", sha256.Sum256(data))
	rec := knowledgeReceipt{Job: key, Task: job.request}
	if _, err := os.Lstat(receiptPath); err == nil {
		b, e := externalInput(receiptPath, root)
		rec = knowledgeReceipt{}
		receiptDecoder := json.NewDecoder(bytes.NewReader(b))
		receiptDecoder.DisallowUnknownFields()
		if e != nil || receiptDecoder.Decode(&rec) != nil || receiptDecoder.Decode(new(any)) != io.EOF || rec.Task == "" || rec.Job != key || len(rec.Digest) != 64 || strings.IndexFunc(rec.Digest, func(r rune) bool { return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') }) >= 0 {
			return nil, errors.New("knowledge receipt does not match the dispatch")
		}
		req.Resume = true
		req.ExpectedDigest = rec.Digest
	} else if !os.IsNotExist(err) || cmd != "shape" || job.inv.hash != "" {
		return nil, errors.New("knowledge intake requires the original Shape job and receipt")
	}
	if rec.Task == "" {
		return nil, errors.New("knowledge requires the original request")
	}
	req.Task = rec.Task
	if cmd == "build" || cmd == "resume" || cmd == "resume-corrected" {
		approval, e := project.ReadApproval(root, slug)
		if e != nil || approval == nil || rec.Approval == "" || rec.Approval != approval.SHA256 {
			return nil, errors.New("knowledge needs the same approved Intent")
		}
	}
	snapshot, e := knowledge.Prepare(ctx, req)
	if e != nil {
		return nil, e
	}
	if !req.Resume {
		rec.Digest = snapshot.Digest
		if e = rec.save(receiptPath); e != nil {
			return nil, e
		}
	}
	if cmd == "shape" {
		job.dispatchRequest = rec.Task
	}
	if cmd == "approve" {
		fmt.Fprintf(os.Stderr, "Knowledge SHA-256: %s\n", rec.Digest)
		if job.inv.hash != "" {
			return func() error {
				a, e := project.ReadApproval(root, slug)
				if e != nil || a == nil || a.SHA256 != job.inv.hash {
					return errors.New("approved Intent does not match knowledge job")
				}
				rec.Approval = a.SHA256
				return rec.save(receiptPath)
			}, nil
		}
	}
	return nil, nil
}

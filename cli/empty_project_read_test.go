package main

import (
	"encoding/json"
	"testing"
)

func TestReadCommandsRejectEmptyProject(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		detail string
	}{
		{"context", []string{"context"}, "kogen context: --project must not be empty"},
		{"list", []string{"intent", "list", "--json"}, "kogen intent list: --project must not be empty"},
		{"inspect", []string{"intent", "inspect", "0a1b2c3d", "--json"}, "kogen intent inspect: --project must not be empty"},
		{"preflight", []string{"intent", "preflight", "demo-slug", "--json"}, "kogen intent preflight: --project must not be empty"},
		{"usage", []string{"intent", "usage", "--json"}, "kogen intent usage: --project must not be empty"},
	}
	for _, tc := range tests {
		for _, option := range [][]string{{"--project="}, {"--project", ""}} {
			t.Run(tc.name+"/"+option[0], func(t *testing.T) {
				args := append(append([]string{}, tc.args...), option...)
				var code int
				out := captureStdout(t, func() { _, code = localRead(args) })
				var answer struct {
					Checkout any `json:"checkout"`
					Data     any `json:"data"`
					Error    struct {
						Reason string `json:"reason"`
						Detail string `json:"detail"`
					} `json:"error"`
				}
				if err := json.Unmarshal([]byte(out), &answer); err != nil {
					t.Fatalf("invalid JSON %q: %v", out, err)
				}
				if code != 2 || answer.Error.Reason != "invalid_argument" || answer.Error.Detail != tc.detail || answer.Checkout != nil || answer.Data != nil {
					t.Errorf("exit %d and %s; expected invalid_argument exit 2 with detail %q and no checkout or data", code, out, tc.detail)
				}
			})
		}
	}
}

func TestCompletionAcceptsEmptyProject(t *testing.T) {
	for _, tc := range []struct {
		name   string
		option []string
	}{
		{"equals", []string{"--project="}},
		{"separate", []string{"--project", ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var baselineCode, code int
			baseline := captureStdout(t, func() { _, baselineCode = localRead([]string{"__complete", "build"}) })
			args := append([]string{"__complete", "build"}, tc.option...)
			out := captureStdout(t, func() { _, code = localRead(args) })
			if code != baselineCode || out != baseline {
				t.Errorf("empty project: exit %d output %q; omitted project: exit %d output %q", code, out, baselineCode, baseline)
			}
		})
	}
}

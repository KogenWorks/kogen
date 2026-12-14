package claudecode

import (
	"strings"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestOrganizationPolicyRefusal(t *testing.T) {
	for _, role := range promptRoles {
		t.Run(role, func(t *testing.T) {
			r := roundRun{init: true, s: &session{a: &adapter{}, role: role, sessionID: "fixture"}}
			for _, line := range []string{
				`{"type":"assistant","error":"oauth_org_not_allowed"}`,
				`{"type":"result","session_id":"fixture","subtype":"success","terminal_reason":"api_error","is_error":true,"result":"private provider response"}`,
			} {
				if err := r.line([]byte(line)); err != nil {
					t.Fatal(err)
				}
			}
			_, err := r.finish(1, false, "")
			e, ok := sys.AsError(err)
			if !ok || e.Reason != executor.ReasonAuthRefused || isBlocked(err) || !strings.Contains(err.Error(), "oauth_org_not_allowed") || strings.Contains(err.Error(), "private provider response") || strings.Contains(err.Error(), "login") {
				t.Fatalf("expected non-retryable organization refusal without login advice or provider text, got %v", err)
			}
		})
	}
}

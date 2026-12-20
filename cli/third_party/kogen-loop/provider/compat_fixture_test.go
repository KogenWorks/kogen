package provider

import (
	"os"

	"github.com/KogenAI/kogen-loop/sys"
	"testing"
)

const chatFixtureOrigin = "https://chat.fixture.test"

// chatRole is the openai-compatible role whose route is the scripted transport of obsEnv.
var chatRole = Role{Provider: "openai-compatible", Model: "kimi-k3", Effort: "high", BaseURL: chatFixtureOrigin + "/v1"}

// chatRole is the openai-compatible role whose base_url is the keyless local fake.
func (f *keyFake) chatRole() Role {
	return Role{Provider: "openai-compatible", Model: "kimi-k3", Effort: "high", BaseURL: f.srv.URL + "/v1"}
}

// compatKeyEnv is a test world with no saved key whose only route is the local fake at its base_url.
func compatKeyEnv(t *testing.T, h ...handler) (*env, *keyFake) {
	t.Helper()
	f := newKeyFake(t, h...)
	e := newEnv(t, nil)
	e.s = sys.NewWith([]string{"HOME=" + e.home, "PATH=" + os.Getenv("PATH")}, e.home)
	e.s.Stdout, e.s.Stderr = e.out, e.errs
	return e, f
}

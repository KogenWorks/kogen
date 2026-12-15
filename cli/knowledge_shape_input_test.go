package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/knowledge"
)

const shapeFixtureSVG = "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"8\" height=\"8\"><rect width=\"8\" height=\"8\" fill=\"#257\"/></svg>\n"
const shapeFixtureRoleMarker = "# Knowledge for the Shape phase\n"
const shapeFixtureAssetPrefix = "Approved asset under artwork-approval r1: "

var errShapeFixtureReferenceMissing = errors.New("artwork reference missing from recorded Shape input")

func TestShapeExecutorReceivesApprovedArtwork(t *testing.T) {
	root, input := recordKnowledgeShapeInput(t)
	if err := checkKnowledgeShapeInput(root, input, shapeFixtureSVG); err != nil {
		t.Fatalf("got %v; want Shape role and exact approved SVG at recorded reference", err)
	}
}

func TestShapeInputCheckerRejectsMissingArtworkReference(t *testing.T) {
	root, input := recordKnowledgeShapeInput(t)
	if err := checkKnowledgeShapeInput(root, input, shapeFixtureSVG); err != nil {
		t.Fatalf("got %v; want valid recorded input before removal", err)
	}
	lines := strings.Split(input, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, shapeFixtureAssetPrefix) {
			lines[i] = ""
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".kogen/local/knowledge/shape.md")); err != nil {
		t.Fatalf("got %v; want the Shape phase file still on disk", err)
	}
	if err := checkKnowledgeShapeInput(root, strings.Join(lines, "\n"), shapeFixtureSVG); !errors.Is(err, errShapeFixtureReferenceMissing) {
		t.Fatalf("got %v; want missing artwork reference error", err)
	}
}

func checkKnowledgeShapeInput(root, input, svg string) error {
	if !strings.Contains(input, shapeFixtureRoleMarker) {
		return errors.New("Shape role marker missing from recorded input")
	}
	for line := range strings.SplitSeq(input, "\n") {
		ref, ok := strings.CutPrefix(line, shapeFixtureAssetPrefix)
		if !ok {
			continue
		}
		if !filepath.IsLocal(ref) {
			return fmt.Errorf("got artwork reference %q; want a local checkout path", ref)
		}
		data, err := os.ReadFile(filepath.Join(root, ref))
		if err != nil {
			return err
		}
		if string(data) != svg {
			return fmt.Errorf("got SVG bytes %q; want %q", data, svg)
		}
		return nil
	}
	return errShapeFixtureReferenceMissing
}

func recordKnowledgeShapeInput(t *testing.T) (string, string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, bin, install := filepath.Join(base, "repo"), filepath.Join(base, "bin"), filepath.Join(base, "install")
	for _, dir := range []string{root, bin, filepath.Join(install, "lib/cucumber/node_modules/@cucumber/cucumber")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	for _, pair := range os.Environ() {
		key, _, _ := strings.Cut(pair, "=")
		if strings.HasPrefix(key, "KOGEN_") || strings.HasPrefix(key, "GIT_") {
			t.Setenv(key, "")
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("HOME", base)
	t.Setenv("XDG_CONFIG_HOME", base)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("KOGEN_CUCUMBER", "")
	t.Setenv("KOGEN_QUINT", "")
	t.Setenv("KOGEN_NODE", "")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("got git %v: %v\n%s; want success", args, err, out)
		}
	}
	git("init", "-q")
	writeKnowledgeFixture(t, ".gitignore", "/.kogen/local/\n")
	writeKnowledgeFixture(t, ".kogen/project.yaml", "version: 1\ncommands:\n  acceptance: {run: ': > \"$KOGEN_ACCEPTANCE_REPORT\"', steps_dir: features/steps}\n")
	writeKnowledgeFixture(t, ".kogen/models.yaml", "models:\n  shape: {executor: antigravity, model: gemini-4-neon, effort: high}\n")
	git("add", ".")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "Fixture")
	node := filepath.Join(bin, "node")
	writeKnowledgeFixture(t, filepath.Join(install, "node-path"), node+"\n")
	writeKnowledgeFixture(t, node, "#!/bin/sh\nexit 93\n")
	capture := filepath.Join(base, "shape-input.json")
	t.Setenv("SHAPE_FIXTURE_CAPTURE", capture)
	agy := filepath.Join(bin, "agy")
	writeKnowledgeFixture(t, agy, `#!/bin/sh
set -eu
if [ "$1" = --version ]; then
  printf 'fixture\n'
  exit 0
fi
IFS= read -r input
printf '%s\n' "$input" > "$SHAPE_FIXTURE_CAPTURE"
exit 37
`)
	for _, file := range []string{node, agy} {
		if err := os.Chmod(file, 0700); err != nil {
			t.Fatal(err)
		}
	}
	const slug = "artwork-fixture"
	request := filepath.Join(base, "request.md")
	writeKnowledgeFixture(t, request, "Use the approved artwork on the bookmark card.\n")
	token := filepath.Join(base, "placeholder")
	writeKnowledgeFixture(t, token, "synthetic-noncredential")
	t.Setenv("KOGEN_STUDIO_TOKEN_FILE", token)
	pin := knowledge.Pin{ID: "artwork-approval", Revision: 1}
	sum := fmt.Sprintf("%x", sha256.Sum256([]byte(shapeFixtureSVG)))
	job := knowledgeJob{Root: root, Slug: slug, ID: "artwork-fixture", Server: "https://studio.invalid", Workspace: "workspace", Product: "product", Decisions: []knowledge.Pin{pin}, Assets: []knowledge.Asset{{AssetID: "artwork", Path: "artwork.svg", SHA256: sum, Revision: 1, Approval: pin}}}
	raw, err := json.Marshal(job)
	if err != nil {
		t.Fatal(err)
	}
	jobPath := filepath.Join(base, "job.json")
	writeKnowledgeFixture(t, jobPath, string(raw))
	t.Setenv("KOGEN_KNOWLEDGE_JOB", jobPath)
	transport := http.DefaultTransport
	http.DefaultTransport = shapeFixtureStudio{sum: sum}
	t.Cleanup(func() { http.DefaultTransport = transport })
	code := run([]string{"intent", "shape", slug, request}, func() (string, error) { return install, nil })
	data, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("got capture read error %v and command exit %d; want recorded Shape input", err, code)
	}
	var wire struct {
		Event   string
		Message struct{ Role, Content string }
	}
	if err := json.Unmarshal(data, &wire); err != nil || wire.Event != "user" || wire.Message.Role != "user" {
		t.Fatalf("got executor input %q (%v); want the recorded agy user message", data, err)
	}
	return root, wire.Message.Content
}

type shapeFixtureStudio struct{ sum string }

func (s shapeFixtureStudio) RoundTrip(req *http.Request) (*http.Response, error) {
	defer req.Body.Close()
	var call struct {
		Params struct {
			Name      string
			Arguments struct{ Action string }
		}
	}
	if req.Method != "POST" || req.URL.String() != "https://studio.invalid/mcp" || json.NewDecoder(req.Body).Decode(&call) != nil {
		return nil, errors.New("unexpected local Studio request")
	}
	var payload string
	switch call.Params.Name + "/" + call.Params.Arguments.Action {
	case "studio_products/show":
		payload = `{"product":{"id":"product"}}`
	case "studio_room/show":
		payload = `{"product_id":"product","record":{"id":"artwork-approval","kind":"decision","product_ids":["product"],"accepted_revision":1,"accepted":{"revision":1,"title":"Approved art","body":"Use the approved artwork.","sources":[{"attachment":{"asset_id":"artwork","revision":1}}]}}}`
	case "studio_asset/show":
		payload = fmt.Sprintf(`{"asset":{"workspace_id":"workspace","id":"artwork","visibility":"workspace","latest":{"revision":1,"rights_notice":"Synthetic fixture","sha256":%q,"original_filename":"artwork.svg","status":{"selection":"selected","proposal":"not_proposed","scope":"workspace"}}}}`, s.sum)
	case "studio_asset/read":
		payload = fmt.Sprintf(`{"id":"artwork","original_filename":"artwork.svg","sha256":%q,"revision":1,"offset":0,"total_bytes":%d,"content_base64":%q}`, s.sum, len(shapeFixtureSVG), base64.StdEncoding.EncodeToString([]byte(shapeFixtureSVG)))
	default:
		return nil, fmt.Errorf("unexpected local Studio call: %+v", call)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"jsonrpc":"2.0","id":1,"result":{"structuredContent":{"result":` + payload + `}}}`))}, nil
}

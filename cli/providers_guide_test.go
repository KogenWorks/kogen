package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

const qualificationRecord = "spec/reference/model-family-qualification.md"

const reviewModelSentence = "The default review model has no qualification record; the verified Review is gpt-6.1-sol at high or claude-sonnet-5-5 at medium."

// acceptedProviderNames reads the names from the unknown-provider message in main.go, since no exported list exists.
func acceptedProviderNames(t *testing.T) []string {
	t.Helper()
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`unknown provider '%s' \(supported: ([a-z, -]+)\)`).FindSubmatch(source)
	if m == nil {
		t.Fatal("main.go has no unknown-provider message listing the accepted names")
	}
	var names []string
	for _, name := range strings.Split(string(m[1]), ",") {
		names = append(names, strings.TrimSpace(name))
	}
	return names
}

func tableCells(line string) []string {
	line = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	cells := strings.Split(line, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

// providerRows returns the table rows keyed by provider name, in a page's one comparison table.
func providerRows(page string) map[string][]string {
	rows := map[string][]string{}
	for _, line := range strings.Split(page, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
			continue
		}
		cells := tableCells(line)
		name := strings.ReplaceAll(cells[0], "`", "")
		if name == "Provider" || strings.Trim(name, "-: ") == "" {
			continue
		}
		rows[name] = cells
	}
	return rows
}

var roleOrder = [3]string{"Shape", "Build", "Review"}

type roleClaim struct {
	state  string
	model  string
	effort string
}

// fixedRoleClaims holds the fixed state of each of the eighteen provider and role cells.
var fixedRoleClaims = map[string][3]roleClaim{
	"chatgpt": {
		{state: "role verified", model: "chatgpt/gpt-6.1-sol", effort: "high"},
		{state: "role verified", model: "chatgpt/gpt-6.1-sol", effort: "medium"},
		{state: "role verified", model: "chatgpt/gpt-6.1-sol", effort: "high"},
	},
	"supergrok":   {{state: "configurable"}, {state: "configurable"}, {state: "configurable"}},
	"opencode-go": {{state: "configurable"}, {state: "configurable"}, {state: "configurable"}},
	"anthropic": {
		{state: "configurable"},
		{state: "configurable"},
		{state: "role verified", model: "anthropic/claude-sonnet-5-5", effort: "medium"},
	},
	"claude-code": {{state: "configurable"}, {state: "configurable"}, {state: "configurable"}},
}

var (
	verifiedWord     = regexp.MustCompile(`(?i)\bverified\b`)
	worksOrSupported = regexp.MustCompile(`(?i)\b(works|supported)\b`)
	studioLink       = regexp.MustCompile(`(?:https?://)?app\.kogen\.studio[^\s)\]>]*`)
)

// roleCellProblem checks the three '; '-separated role entries of one provider row against the
// fixed states, or returns "" when every entry is exactly its fixed claim with its evidence.
func roleCellProblem(provider, cell string) string {
	claims, fixed := fixedRoleClaims[provider]
	if !fixed {
		for _, entry := range strings.Split(cell, "; ") {
			if _, status, ok := strings.Cut(entry, ": "); !ok || status != "not qualified" {
				return provider + ": roles entry " + entry + " of a compatible host is not 'Role: not qualified'"
			}
		}
		return ""
	}
	entries := strings.Split(cell, "; ")
	if len(entries) != 3 {
		return provider + ": the roles cell must hold three entries, one per role: " + cell
	}
	for i, entry := range entries {
		role, claim := roleOrder[i], claims[i]
		who := provider + " " + role
		if worksOrSupported.MatchString(entry) {
			return who + ": the cell uses the word works or supported: " + entry
		}
		if claim.state != "role verified" && verifiedWord.MatchString(entry) {
			return who + ": the word verified appears outside a role verified cell: " + entry
		}
		switch claim.state {
		case "configurable":
			if entry != "configurable: "+role {
				return who + ": the cell must read exactly 'configurable: " + role + "': " + entry
			}
		case "role verified":
			want := "role verified: " + role + ": verified (`" + qualificationRecord + "`, `" + claim.model + "`, `" + claim.effort + "`)"
			if entry != want {
				return who + ": the cell must read exactly " + want + ": " + entry
			}
			if info, err := os.Stat("../" + qualificationRecord); err != nil || !info.Mode().IsRegular() {
				return who + ": the qualification record " + qualificationRecord + " does not exist"
			}
		}
	}
	return ""
}

func guideProblem(page string, names []string) string {
	rows := providerRows(page)
	for _, name := range names {
		row, ok := rows[name]
		if !ok {
			return "the comparison table has no row for provider " + name
		}
		if len(row) != 5 {
			return "the row of " + name + " does not have five columns"
		}
		if problem := roleCellProblem(name, row[2]); problem != "" {
			return problem
		}
	}
	return ""
}

func readProvidersGuide(t *testing.T) string {
	t.Helper()
	page, err := os.ReadFile("../docs/providers.md")
	if err != nil {
		t.Fatal(err)
	}
	return string(page)
}

func TestProvidersGuideHasARowForEveryAcceptedProvider(t *testing.T) {
	names := acceptedProviderNames(t)
	if len(names) == 0 {
		t.Fatal("no accepted provider names")
	}
	if problem := guideProblem(readProvidersGuide(t), names); problem != "" {
		t.Error(problem)
	}
}

const chatgptRolesCell = "role verified: Shape: verified (`spec/reference/model-family-qualification.md`, `chatgpt/gpt-6.1-sol`, `high`); role verified: Build: verified (`spec/reference/model-family-qualification.md`, `chatgpt/gpt-6.1-sol`, `medium`); role verified: Review: verified (`spec/reference/model-family-qualification.md`, `chatgpt/gpt-6.1-sol`, `high`)"

func TestProvidersGuideRejectsAMissingRowAndAMissingRecord(t *testing.T) {
	head := "| Provider | Account or key needed | Roles verified | Built in or custom endpoint | Setup |\n| --- | --- | --- | --- | --- |\n"
	good := head + "| `chatgpt` | account | " + chatgptRolesCell + " | Built in | [Sign in](getting-started.md) |\n"
	if problem := guideProblem(good, []string{"chatgpt"}); problem != "" {
		t.Errorf("an existing record was rejected: %s", problem)
	}
	missing := strings.ReplaceAll(good, "model-family-qualification.md", "no-such-record.md")
	if guideProblem(missing, []string{"chatgpt"}) == "" {
		t.Error("a verified role with a missing record was accepted")
	}
	if guideProblem(good, []string{"chatgpt", "supergrok"}) == "" {
		t.Error("a table without a row for supergrok was accepted")
	}
}

func TestProvidersGuideChecksTheFixedCellStates(t *testing.T) {
	anthropicGood := "configurable: Shape; configurable: Build; role verified: Review: verified (`" + qualificationRecord + "`, `anthropic/claude-sonnet-5-5`, `medium`)"
	for _, good := range []struct{ provider, cell string }{
		{"chatgpt", chatgptRolesCell},
		{"anthropic", anthropicGood},
		{"supergrok", "configurable: Shape; configurable: Build; configurable: Review"},
	} {
		if problem := roleCellProblem(good.provider, good.cell); problem != "" {
			t.Errorf("a fixed cell was rejected: %s", problem)
		}
	}
	bad := []struct{ name, provider, cell string }{
		{"verified without a state word", "anthropic", "configurable: Shape; configurable: Build; Review: verified"},
		{"a supergrok cell reading connection tested", "supergrok", "connection tested: Shape; configurable: Build; configurable: Review"},
		{"a missing record path", "chatgpt", strings.ReplaceAll(chatgptRolesCell, "model-family-qualification.md", "no-such-record.md")},
		{"missing model and effort", "chatgpt", strings.Replace(chatgptRolesCell, "role verified: Shape: verified (`"+qualificationRecord+"`, `chatgpt/gpt-6.1-sol`, `high`)", "role verified: Shape: verified (`"+qualificationRecord+"`)", 1)},
		{"verified inside a configurable cell", "supergrok", "configurable: Shape; configurable: Build verified; configurable: Review"},
		{"an opencode-go cell reading role verified", "opencode-go", "configurable: Shape; configurable: Build; role verified: Review: verified (`" + qualificationRecord + "`, `opencode-go/x`, `high`)"},
		{"a bare not qualified cell", "supergrok", "Shape: not qualified; configurable: Build; configurable: Review"},
		{"a works claim", "supergrok", "configurable: Shape works; configurable: Build; configurable: Review"},
	}
	for _, c := range bad {
		if roleCellProblem(c.provider, c.cell) == "" {
			t.Errorf("an over-claiming cell was accepted: %s", c.name)
		}
	}
}

func TestProvidersGuideKeepsTheCompatibleRouteFacts(t *testing.T) {
	page := readProvidersGuide(t)
	for _, want := range []string{
		"kogen provider login openai-compatible",
		"The Chat Completions route streams its reply, and a first byte that arrives 60 seconds late is still waited for.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("docs/providers.md does not contain: %s", want)
		}
	}
	for _, link := range studioLink.FindAllString(page, -1) {
		t.Errorf("docs/providers.md links to %s, which is not an allowed link", link)
	}
	for _, obsolete := range []string{"does not yet stream", "arrives whole", "45 seconds", "45-second"} {
		if strings.Contains(page, obsolete) {
			t.Errorf("docs/providers.md still contains the obsolete wording: %s", obsolete)
		}
	}
	if problem := messagesCompatibleProblem(page); problem != "" {
		t.Error(problem)
	}
}

func TestProvidersGuideConfigurationNamesTheDefaultReviewEvidence(t *testing.T) {
	data, err := os.ReadFile("../docs/configuration.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	at := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "Defaults are ") {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatal("docs/configuration.md has no defaults line")
	}
	if !strings.Contains(lines[at], "`gpt-6.1-terra` at `medium` for review") {
		t.Errorf("the defaults line no longer names gpt-6.1-terra at medium for review: %s", lines[at])
	}
	if at+1 >= len(lines) || lines[at+1] != reviewModelSentence {
		t.Error("the line after the defaults line is not the review model sentence: " + reviewModelSentence)
	}
	if strings.Contains(readProvidersGuide(t), reviewModelSentence) {
		t.Error("the review model sentence belongs in docs/configuration.md only")
	}
}

// messagesCompatibleProblem reports the first missing fact of the experimental
// messages-compatible documentation, or "" when the page documents it honestly.
func messagesCompatibleProblem(page string) string {
	row, ok := providerRows(page)["messages-compatible"]
	if !ok {
		return "the comparison table has no row for provider messages-compatible"
	}
	if len(row) != 5 {
		return "the row of messages-compatible does not have five columns"
	}
	if row[2] != "Shape: not qualified; Build: not qualified; Review: not qualified" {
		return "messages-compatible claims a qualified role: " + row[2]
	}
	start := strings.Index(page, "\n## messages-compatible\n")
	if start < 0 {
		return "docs/providers.md has no messages-compatible section"
	}
	section := page[start:]
	if end := strings.Index(section[1:], "\n## "); end >= 0 {
		section = section[:end+1]
	}
	for _, want := range []string{
		"experimental",
		"kogen provider login messages-compatible",
		"https://messages.example.com",
		"placeholder",
		"base_url",
	} {
		if !strings.Contains(section, want) {
			return "the messages-compatible section does not contain: " + want
		}
	}
	return ""
}

//go:build spec

package spec_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

type gherkinStep struct {
	keyword string
	text    string
	line    int
	doc     string
	table   [][]string
}

type gherkinScenario struct {
	file  string
	name  string
	line  int
	tags  []string
	steps []gherkinStep
}

type stepDef struct {
	pattern *regexp.Regexp
	raw     string
	fn      func(t *testing.T, w *specWorld, m []string, st gherkinStep)
	hits    atomic.Int64
}

var (
	reqHeadingRe = regexp.MustCompile(`^###\s+([A-Z]+-[0-9]+):`)
	tagRe        = regexp.MustCompile(`^@([A-Z]+-[0-9]+)$`)
)

func loadProseRequirements(t *testing.T) (map[string]string, []string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("prose", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if len(files) == 0 {
		t.Fatal("no prose files under spec/prose")
	}
	reqs := map[string]string{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			m := reqHeadingRe.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				continue
			}
			id := m[1]
			if prev, exists := reqs[id]; exists {
				t.Fatalf("duplicate requirement ID %s in %s:%d (first in %s)", id, f, i+1, prev)
			}
			reqs[id] = fmt.Sprintf("%s:%d", f, i+1)
		}
	}
	if len(reqs) == 0 {
		t.Fatal("no requirement IDs found in spec/prose/*.md")
	}
	return reqs, files
}

func checkReadmeListsFiles(t *testing.T, proseFiles, featureFiles []string) {
	t.Helper()
	data, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(data)
	for _, f := range append(slices.Clone(proseFiles), featureFiles...) {
		rel := filepath.ToSlash(f)
		if !strings.Contains(readme, rel) {
			t.Fatalf("spec/README.md does not name %s", rel)
		}
	}
}

func parseFeatureFiles(t *testing.T) ([]gherkinScenario, []string) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("features", "*.feature"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	if len(files) == 0 {
		t.Fatal("no feature files under spec/features")
	}
	var all []gherkinScenario
	for _, f := range files {
		scs, err := parseFeatureFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if len(scs) == 0 {
			t.Fatalf("%s: contains no scenarios", f)
		}
		all = append(all, scs...)
	}
	return all, files
}

func parseFeatureFile(path string) ([]gherkinScenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var (
		hasFeature   bool
		featureTags  []string
		ruleTags     []string
		pendingTags  []string
		bgSteps      []gherkinStep
		inBackground bool
		cur          *gherkinScenario
		inOutline    bool
		inExamples   bool
		exHeaders    []string
		exRows       [][]string
		out          []gherkinScenario
		seenNames    = map[string]bool{}
	)

	flushScenario := func() error {
		if cur == nil {
			return nil
		}
		if len(cur.steps) == 0 {
			return fmt.Errorf("line %d: scenario %q has no steps", cur.line, cur.name)
		}
		hasThen := false
		for _, st := range cur.steps {
			if st.keyword == "Then" {
				hasThen = true
				break
			}
		}
		if !hasThen {
			return fmt.Errorf("line %d: scenario %q has no Then step", cur.line, cur.name)
		}
		if inOutline {
			if len(exHeaders) == 0 || len(exRows) == 0 {
				return fmt.Errorf("line %d: scenario outline %q has no Examples rows", cur.line, cur.name)
			}
			for rIdx, row := range exRows {
				sc := *cur
				sc.name = fmt.Sprintf("%s #%d", cur.name, rIdx+1)
				sc.steps = make([]gherkinStep, len(cur.steps))
				for i, st := range cur.steps {
					sc.steps[i] = substituteRow(st, exHeaders, row)
				}
				if seenNames[sc.name] {
					return fmt.Errorf("line %d: duplicate scenario name %q", sc.line, sc.name)
				}
				seenNames[sc.name] = true
				out = append(out, sc)
			}
		} else {
			if seenNames[cur.name] {
				return fmt.Errorf("line %d: duplicate scenario name %q", cur.line, cur.name)
			}
			seenNames[cur.name] = true
			out = append(out, *cur)
		}
		cur = nil
		inOutline = false
		inExamples = false
		exHeaders = nil
		exRows = nil
		return nil
	}

	stepTarget := func() *[]gherkinStep {
		if inBackground {
			return &bgSteps
		}
		if cur != nil {
			return &cur.steps
		}
		return nil
	}

	for i := 0; i < len(lines); i++ {
		raw := lines[i]
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, `"""`) {
			target := stepTarget()
			if target == nil || len(*target) == 0 {
				return nil, fmt.Errorf("line %d: doc string without preceding step", i+1)
			}
			var doc []string
			closed := false
			for i++; i < len(lines); i++ {
				if strings.TrimSpace(lines[i]) == `"""` {
					closed = true
					break
				}
				doc = append(doc, lines[i])
			}
			if !closed {
				return nil, fmt.Errorf("line %d: unterminated doc string", i+1)
			}
			(*target)[len(*target)-1].doc = strings.Join(doc, "\n")
			continue
		}
		if strings.HasPrefix(trimmed, "@") {
			if inExamples {
				if err := flushScenario(); err != nil {
					return nil, err
				}
			}
			for _, tok := range strings.Fields(trimmed) {
				if !strings.HasPrefix(tok, "@") {
					return nil, fmt.Errorf("line %d: invalid tag token %q", i+1, tok)
				}
				pendingTags = append(pendingTags, tok)
			}
			continue
		}
		if strings.HasPrefix(trimmed, "Feature:") {
			if hasFeature {
				return nil, fmt.Errorf("line %d: duplicate Feature header", i+1)
			}
			hasFeature = true
			featureTags = append([]string(nil), pendingTags...)
			pendingTags = nil
			continue
		}
		if !hasFeature {
			return nil, fmt.Errorf("line %d: unexpected line before Feature: %q", i+1, trimmed)
		}
		if strings.HasPrefix(trimmed, "Rule:") {
			if err := flushScenario(); err != nil {
				return nil, err
			}
			inBackground = false
			ruleTags = append([]string(nil), pendingTags...)
			pendingTags = nil
			continue
		}
		if strings.HasPrefix(trimmed, "Background:") {
			if err := flushScenario(); err != nil {
				return nil, err
			}
			if len(pendingTags) > 0 {
				return nil, fmt.Errorf("line %d: tags are not allowed on Background", i+1)
			}
			inBackground = true
			bgSteps = nil
			continue
		}
		if name, ok := strings.CutPrefix(trimmed, "Scenario Outline:"); ok {
			if err := flushScenario(); err != nil {
				return nil, err
			}
			inBackground = false
			inOutline = true
			tags := slices.Concat(featureTags, ruleTags, pendingTags)
			pendingTags = nil
			cur = &gherkinScenario{
				file:  filepath.ToSlash(path),
				name:  strings.TrimSpace(name),
				line:  i + 1,
				tags:  tags,
				steps: slices.Clone(bgSteps),
			}
			continue
		}
		if name, ok := strings.CutPrefix(trimmed, "Scenario:"); ok {
			if err := flushScenario(); err != nil {
				return nil, err
			}
			inBackground = false
			inOutline = false
			tags := slices.Concat(featureTags, ruleTags, pendingTags)
			pendingTags = nil
			cur = &gherkinScenario{
				file:  filepath.ToSlash(path),
				name:  strings.TrimSpace(name),
				line:  i + 1,
				tags:  tags,
				steps: slices.Clone(bgSteps),
			}
			continue
		}
		if strings.HasPrefix(trimmed, "Examples:") {
			if !inOutline || cur == nil {
				return nil, fmt.Errorf("line %d: Examples outside Scenario Outline", i+1)
			}
			inExamples = true
			exHeaders = nil
			continue
		}
		if strings.HasPrefix(trimmed, "|") && strings.HasSuffix(trimmed, "|") {
			cells := parseTableRow(trimmed)
			if inExamples {
				if exHeaders == nil {
					exHeaders = cells
				} else {
					if len(cells) != len(exHeaders) {
						return nil, fmt.Errorf("line %d: example row width mismatch", i+1)
					}
					exRows = append(exRows, cells)
				}
				continue
			}
			target := stepTarget()
			if target == nil || len(*target) == 0 {
				return nil, fmt.Errorf("line %d: table without preceding step", i+1)
			}
			(*target)[len(*target)-1].table = append((*target)[len(*target)-1].table, cells)
			continue
		}
		kw, rest, ok := splitStep(trimmed)
		if !ok {
			return nil, fmt.Errorf("line %d: unexpected line %q", i+1, trimmed)
		}
		if len(pendingTags) > 0 {
			return nil, fmt.Errorf("line %d: stray tags before step", i+1)
		}
		target := stepTarget()
		if target == nil {
			return nil, fmt.Errorf("line %d: step outside Scenario or Background", i+1)
		}
		if inExamples {
			return nil, fmt.Errorf("line %d: step inside Examples", i+1)
		}
		*target = append(*target, gherkinStep{keyword: kw, text: rest, line: i + 1})
	}
	if len(pendingTags) > 0 {
		return nil, fmt.Errorf("trailing tags with no scenario")
	}
	if err := flushScenario(); err != nil {
		return nil, err
	}
	return out, nil
}

func splitStep(line string) (string, string, bool) {
	for _, kw := range []string{"Given", "When", "Then", "And", "But"} {
		if rest, ok := strings.CutPrefix(line, kw+" "); ok {
			return kw, strings.TrimSpace(rest), true
		}
	}
	return "", "", false
}

func parseTableRow(line string) []string {
	inner := strings.TrimPrefix(strings.TrimSuffix(line, "|"), "|")
	parts := strings.Split(inner, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func substituteRow(st gherkinStep, headers, row []string) gherkinStep {
	repl := func(s string) string {
		for i, h := range headers {
			s = strings.ReplaceAll(s, "<"+h+">", row[i])
		}
		return s
	}
	st.text = repl(st.text)
	st.doc = repl(st.doc)
	if len(st.table) > 0 {
		cp := make([][]string, len(st.table))
		for r, cols := range st.table {
			cp[r] = make([]string, len(cols))
			for c, v := range cols {
				cp[r][c] = repl(v)
			}
		}
		st.table = cp
	}
	return st
}

func verifyTraceability(t *testing.T, reqs map[string]string, scenarios []gherkinScenario) {
	t.Helper()
	covered := map[string]bool{}
	for _, sc := range scenarios {
		hasReq := false
		for _, tag := range sc.tags {
			m := tagRe.FindStringSubmatch(tag)
			if m == nil {
				t.Fatalf("%s:%d: invalid tag %q", sc.file, sc.line, tag)
			}
			id := m[1]
			if _, ok := reqs[id]; !ok {
				t.Fatalf("%s:%d: unknown requirement tag %s", sc.file, sc.line, tag)
			}
			covered[id] = true
			hasReq = true
		}
		if !hasReq {
			t.Fatalf("%s:%d: scenario %q has no requirement tag", sc.file, sc.line, sc.name)
		}
	}
	var missing []string
	for id := range reqs {
		if !covered[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		t.Fatalf("prose requirements without scenarios: %s", strings.Join(missing, ", "))
	}
}

func matchStep(defs []*stepDef, st gherkinStep) (*stepDef, []string, error) {
	var matched *stepDef
	var groups []string
	for _, d := range defs {
		m := d.pattern.FindStringSubmatch(st.text)
		if m == nil {
			continue
		}
		if matched != nil {
			return nil, nil, fmt.Errorf("ambiguous step %q matches both %q and %q", st.text, matched.raw, d.raw)
		}
		matched = d
		groups = m
	}
	if matched == nil {
		return nil, nil, fmt.Errorf("unbound step %q", st.text)
	}
	return matched, groups, nil
}

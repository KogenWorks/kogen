package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
)

// The two credential states, with the labels docs/providers.md defines and Kogen.dev uses.
// Every line the CLI prints about them takes its label from these constants.
const (
	labelKeySaved     = "key saved"
	labelRoleVerified = "role verified"
)

// keySavedStatus reports whether a `kogen provider list` status line shows a stored usable login.
func keySavedStatus(state string) bool {
	for _, p := range []string{"key saved", "signed in", "token saved", "managed access snapshot fresh"} {
		if strings.HasPrefix(state, p) {
			return true
		}
	}
	return false
}

// joinStates is the held labels joined by "; ", or none.
func joinStates(held []string) string {
	if len(held) == 0 {
		return "none"
	}
	return strings.Join(held, "; ")
}

// roleVerifiedIn reports whether the provider's row of the qualification table in the docs text
// has `<Role>: verified (` for the role.
func roleVerifiedIn(docs, name, role string) bool {
	if role == "" {
		return false
	}
	want := strings.ToUpper(role[:1]) + role[1:] + ": verified ("
	for _, line := range strings.Split(docs, "\n") {
		if strings.HasPrefix(line, "| `"+name+"` |") {
			for _, cell := range strings.Split(line, "|") {
				if strings.Contains(cell, want) {
					return true
				}
			}
		}
	}
	return false
}

// shippedDocs is the docs/providers.md shipped with the binary, empty when it is missing.
func shippedDocs(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "docs", "providers.md"))
	if err != nil {
		return ""
	}
	return string(data)
}

// providerStates is the `states <provider>` lines for the status lines of `kogen provider list`.
func providerStates(home string, status []string) []string {
	var out []string
	for _, l := range status {
		name, state, ok := strings.Cut(l, ": ")
		if !ok {
			continue
		}
		var held []string
		if keySavedStatus(state) {
			held = append(held, labelKeySaved)
		}
		out = append(out, "states "+name+": "+joinStates(held))
	}
	return out
}

// roleStatesLine is `states role <role> (<provider>, <model>): <held labels>`.
func roleStatesLine(home, docs, name string, r project.Role, keySaved bool) string {
	var held []string
	if keySaved {
		held = append(held, labelKeySaved)
	}
	if roleVerifiedIn(docs, r.Provider, name) {
		held = append(held, labelRoleVerified)
	}
	return "states role " + name + " (" + r.Provider + ", " + r.Model + "): " + joinStates(held)
}

// loginSaved reports whether the provider has a stored usable login.
func loginSaved(status []string, name string) bool {
	for _, l := range status {
		if n, state, ok := strings.Cut(l, ": "); ok && n == name {
			return keySavedStatus(state)
		}
	}
	return false
}

// stateLines are the lines `kogen provider list` prints after its existing ones: one per
// provider, then one per role of the lineup when it loads.
func stateLines(home, root string, status []string, cfg *project.Config) []string {
	lines := providerStates(home, status)
	if cfg == nil {
		return lines
	}
	docs := shippedDocs(root)
	for _, name := range project.ModelRoles {
		r := cfg.Models[name]
		lines = append(lines, roleStatesLine(home, docs, name, r, loginSaved(status, r.Provider)))
	}
	return lines
}

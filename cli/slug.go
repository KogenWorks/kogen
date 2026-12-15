package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KogenAI/kogen-loop/sys"
)

// The pinned shaping and Build components require this internal identity format.
const maxIntentSlug = 48

func validateSlug(raw string) error {
	var problems []string
	runes := []rune(raw)
	if len(runes) < 3 {
		problems = append(problems, "minimum length is 3 characters")
	}
	var suggestion strings.Builder
	dash := false
	for pos, c := range runes {
		switch {
		case c >= 'A' && c <= 'Z':
			problems = append(problems, fmt.Sprintf("uppercase %q at position %d", c, pos+1))
			suggestion.WriteRune(c + ('a' - 'A'))
			dash = false
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9':
			suggestion.WriteRune(c)
			dash = false
		default:
			if c != '-' {
				problems = append(problems, fmt.Sprintf("invalid character '%c' at position %d", c, pos+1))
			}
			if c == '-' {
				if pos == 0 {
					problems = append(problems, "leading dash at position 1")
				}
				if pos == len(runes)-1 {
					problems = append(problems, fmt.Sprintf("trailing dash at position %d", pos+1))
				}
				if pos > 0 && runes[pos-1] == '-' {
					problems = append(problems, fmt.Sprintf("double dash at position %d", pos+1))
				}
			}
			if !dash && suggestion.Len() > 0 {
				suggestion.WriteByte('-')
			}
			dash = true
		}
	}
	if len(problems) == 0 {
		return nil
	}
	corrected := strings.Trim(suggestion.String(), "-")
	if len(corrected) < 3 {
		corrected += strings.Repeat("x", 3-len(corrected))
	}
	return sys.Fail("intent", "invalid_slug", "Invalid slug: "+strings.Join(problems, "; ")+". Suggestion: "+corrected+" (not accepted automatically).", 2)
}

func shortenedSlug(raw string, attempt int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d", raw, attempt)))
	suffix := fmt.Sprintf("%x", sum[:16])
	prefix := strings.TrimRight(raw[:maxIntentSlug-len(suffix)-1], "-")
	return prefix + "-" + suffix
}

// Reservations retain the full caller input, so a digest collision never redirects a
// continuation. They live with the checkout's other local lifecycle records.
func settleSlug(project, raw string) (string, error) {
	return resolveSlug(project, raw, true)
}

func lookupSlug(project, raw string) (string, error) {
	return resolveSlug(project, raw, false)
}

func ownedSlug(project, raw string) (string, bool, error) {
	published := filepath.Join(project, "features", "steps", ".kogen-slug-identities")
	entriesPublished, err := os.ReadDir(published)
	if err != nil && !os.IsNotExist(err) {
		return "", false, err
	}
	for _, entry := range entriesPublished {
		if entry.IsDir() {
			continue
		}
		owner, err := os.ReadFile(filepath.Join(published, entry.Name()))
		if err != nil && !os.IsNotExist(err) {
			return "", false, err
		}
		if err == nil && string(owner) == raw {
			return entry.Name(), true, nil
		}
	}
	dir := filepath.Join(project, ".kogen", "local", "slug-identities")
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", false, err
	}
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".reservation-") {
			continue
		}
		owner, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil && !os.IsNotExist(err) {
			return "", false, err
		}
		if err == nil && string(owner) == raw {
			return entry.Name(), true, nil
		}
	}
	return "", false, nil
}

func resolveSlug(project, raw string, reserve bool) (string, error) {
	if err := validateSlug(raw); err != nil {
		return "", err
	}
	if len(raw) <= maxIntentSlug {
		// A settled identity is also a public lookup key.
		return raw, nil
	}
	if slug, found, err := ownedSlug(project, raw); err != nil {
		return "", err
	} else if found {
		return slug, nil
	}
	dir := filepath.Join(project, ".kogen", "local", "slug-identities")
	if reserve {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
	}
	for attempt := 0; ; attempt++ {
		slug := shortenedSlug(raw, attempt)
		published := filepath.Join(project, "features", "steps", ".kogen-slug-identities", slug)
		owner, err := os.ReadFile(published)
		if err == nil {
			if string(owner) == raw {
				return slug, nil
			}
			continue
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		name := filepath.Join(dir, slug)
		owner, err = os.ReadFile(name)
		if err == nil {
			if string(owner) == raw {
				return slug, nil
			}
			continue
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		occupied := false
		for _, base := range []string{filepath.Join(project, ".kogen", "intents"), filepath.Join(project, ".kogen", "local", "shaping")} {
			if _, err := os.Stat(filepath.Join(base, slug)); err == nil {
				occupied = true
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		if occupied {
			continue
		}
		if !reserve {
			return slug, nil
		}
		f, err := os.CreateTemp(dir, ".reservation-")

		if err != nil {
			return "", err
		}
		tmp := f.Name()
		_, err = f.WriteString(raw)
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Link(tmp, name)
		}
		os.Remove(tmp)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		return slug, nil
	}
}

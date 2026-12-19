package main

import (
	"bufio"
	"strconv"
	"strings"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
)

// The guided login: `kogen provider login` with no provider on an interactive terminal. It
// asks which account to use and then runs an existing login. No network call is made.

const accountQuestion = "Which account do you want to use?"

// accountChoices are the answers to the account question, in the order they are listed.
var accountChoices = []string{"ChatGPT", "Claude subscription", "Anthropic API key", "SuperGrok", "OpenCode Go", "Advanced setup"}

// accountProviders maps the choices that run an existing login to the provider it signs in.
var accountProviders = map[string]string{
	"ChatGPT":             "chatgpt",
	"Claude subscription": "claude-code",
	"Anthropic API key":   "anthropic",
	"SuperGrok":           "supergrok",
	"OpenCode Go":         "opencode-go",
}

const chatCompletions = "Chat Completions (openai-compatible)"

// endpointChoices are the custom endpoint kinds Advanced setup offers: Chat Completions only.
// The experimental messages-compatible login is opt-in by its own command, not a guided choice.
func endpointChoices() []string {
	return []string{chatCompletions}
}

// loginGuided asks the account question and runs the chosen login. in is the terminal input.
func loginGuided(s *sys.Session, client *provider.Client, in provider.Input) error {
	lines := bufio.NewReader(in.Reader)
	in.Reader = lines
	choice, err := ask(s, lines, accountQuestion, accountChoices)
	if err != nil {
		return err
	}
	switch choice {
	case "Advanced setup":
		return loginAdvanced(s, client, in, lines)
	case "Anthropic API key", "OpenCode Go":
		// Their existing login reads the key from the terminal with echo off.
		s.Puts("API key:")
		client.Input = &in
	}
	return login(s, client, accountProviders[choice])
}

// ask lists the choices as `<number>) <label>` and returns the label of the one the user types
// by number or label. Anything else refuses; the question is asked once.
func ask(s *sys.Session, lines *bufio.Reader, question string, choices []string) (string, error) {
	s.Puts(question)
	for i, c := range choices {
		s.Puts(strconv.Itoa(i+1) + ") " + c)
	}
	s.Out("Choose a number or a name: ")
	answer, err := readLine(s, lines, "Choice input")
	if err != nil {
		return "", err
	}
	answer = strings.TrimSpace(answer)
	if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(choices) {
		return choices[n-1], nil
	}
	for _, c := range choices {
		if answer != "" && strings.EqualFold(answer, c) {
			return c, nil
		}
	}
	return "", sys.Fail("provider", "login_failed", "'"+answer+"' is not one of the choices; nothing saved", 2)
}

func loginAdvanced(s *sys.Session, client *provider.Client, in provider.Input, lines *bufio.Reader) error {
	if _, err := ask(s, lines, "Which kind of custom endpoint?", endpointChoices()); err != nil {
		return err
	}
	client.Input = &in
	return loginCompatible(s, client, "openai-compatible")
}

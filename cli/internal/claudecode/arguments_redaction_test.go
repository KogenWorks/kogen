package claudecode

import "testing"

func TestRedactUserProxyCredentials(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"attached user", "curl -uuser:pass", "curl -uuser:[redacted]"},
		{"quoted user", `curl -u'user:two words'`, `curl -u'user:[redacted]'`},
		{"joined quoted user", `curl '-uuser:two words'`, `curl '-uuser:[redacted]'`},
		{"equals user", `curl --user=user:pass`, `curl --user=user:[redacted]`},
		{"quoted equals user", `curl --user="user:two words"`, `curl --user="user:[redacted]"`},
		{"joined equals user", `curl "--user=user:two words"`, `curl "--user=user:[redacted]"`},
		{"separate proxy short", `curl -U user:pass`, `curl -U user:[redacted]`},
		{"quoted separate proxy short", `curl -U 'user:two words'`, `curl -U 'user:[redacted]'`},
		{"attached proxy short", `curl -Uuser:pass:tail`, `curl -Uuser:[redacted]`},
		{"quoted attached proxy short", `curl -U"user:two words"`, `curl -U"user:[redacted]"`},
		{"joined proxy short", `curl '-Uuser:two words'`, `curl '-Uuser:[redacted]'`},
		{"equals proxy short", `curl -U=user:pass`, `curl -U=user:[redacted]`},
		{"quoted equals proxy short", `curl -U='user:two words'`, `curl -U='user:[redacted]'`},
		{"separate proxy long", `curl --proxy-user user:pass`, `curl --proxy-user user:[redacted]`},
		{"quoted separate proxy long", `curl --proxy-user "user:two words"`, `curl --proxy-user "user:[redacted]"`},
		{"attached proxy long", `curl --proxy-useruser:pass`, `curl --proxy-useruser:[redacted]`},
		{"quoted attached proxy long", `curl --proxy-user'user:two words'`, `curl --proxy-user'user:[redacted]'`},
		{"joined proxy long", `curl '--proxy-useruser:two words'`, `curl '--proxy-useruser:[redacted]'`},
		{"equals proxy long", `curl --proxy-user=user:pass`, `curl --proxy-user=user:[redacted]`},
		{"quoted equals proxy long", `curl --proxy-user="user:two words"`, `curl --proxy-user="user:[redacted]"`},
		{"joined equals proxy long", `curl "--proxy-user=user:two words"`, `curl "--proxy-user=user:[redacted]"`},
		{"escaped quote joined proxy", `curl "-Uuser:pa\"ss word" tail`, `curl "-Uuser:[redacted]" tail`},
		{"empty password", `curl -Uuser: -ufoo:pass`, `curl -Uuser:[redacted] -ufoo:[redacted]`},
		{"empty username", `curl -U:pass`, `curl -U:[redacted]`},
		{"nonsecret option", `curl --user-agent='client:version' --verbose`, `curl --user-agent='client:version' --verbose`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := redactSecrets(tc.input, nil); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRedactDottedNames(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"combined", `curl --auth.token mysecretvalue123 -d '{"api.key": "anothersecret456"}'`, `curl --auth.token [redacted] -d '{"api.key": "[redacted]"}'`},
		{"api key flag", `curl --api.key examplevalue`, `curl --api.key [redacted]`},
		{"unquoted pair", `auth.token: examplevalue`, `auth.token: [redacted]`},
		{"nonsecret flag", `--log.level info`, `--log.level info`},
		{"nonsecret pair", `"app.name": "demo"`, `"app.name": "demo"`},
		{"api key assignment", `api.key=secret123456`, `api.key=[redacted]`},
		{"access key assignment", `access.key=secret123456`, `access.key=[redacted]`},
		{"private key assignment", `private.key=secret123456`, `private.key=[redacted]`},
		{"qualified signing key assignment", `auth.signing.key=secret123456`, `auth.signing.key=[redacted]`},
		{"nested assignment", `--set=api.key=secret123456`, `--set=api.key=[redacted]`},
		{"exempt assignment", `api.key.path=/tmp/key`, `api.key.path=/tmp/key`},
		{"nonsecret assignment", `api.version=2`, `api.version=2`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := redactSecrets(tc.input, nil); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRedactAttachedHeaders(t *testing.T) {
	tests := []struct{ name, input, want string }{
		{"short authorization", `curl -HAuthorization:Bearer\ topsecret123 https://example.com`, `curl -HAuthorization:[redacted] https://example.com`},
		{"long authorization", `curl --header=Authorization:Bearer\ topsecret123 https://example.com`, `curl --header=Authorization:[redacted] https://example.com`},
		{"api key", `curl -HX-Api-Key:first\ second https://example.com`, `curl -HX-Api-Key:[redacted] https://example.com`},
		{"consecutive secret headers", `curl -HX-Api-Key:first\ second -HX-Token:third\ fourth https://example.com`, `curl -HX-Api-Key:[redacted] -HX-Token:[redacted] https://example.com`},
		{"accept", `curl -HAccept:application/json https://example.com`, `curl -HAccept:application/json https://example.com`},
		{"user agent", `curl -HUser-Agent:my\ agent https://example.com`, `curl -HUser-Agent:my\ agent https://example.com`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := redactSecrets(tc.input, nil); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

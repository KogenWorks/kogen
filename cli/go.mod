module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261230204357-f86c1b9fb1a0
	github.com/KogenAI/kogen-coordinator v0.0.0-20261230035854-17b24272c0a0
	github.com/KogenAI/kogen-executor v0.0.0-20261230151056-c794dc117a36
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261229171407-8805f0517a74
	github.com/KogenAI/kogen-setup v0.0.0-20261230195001-e8f18d41fb5a
	github.com/KogenAI/kogen-shaping v0.0.0-20261229210900-26e84a2aaa0a
	github.com/KogenAI/kogen-verification v0.0.0-20261230163949-efc2f04f4267
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261222191058-eaac9dbb3c06
	github.com/KogenAI/kogen-coordinator v0.0.0-20261221181857-fcbd8e5e29bd
	github.com/KogenAI/kogen-executor v0.0.0-20261223014853-263c6c15fb07
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261222235216-ea11719f0ec5
	github.com/KogenAI/kogen-setup v0.0.0-20261222005132-f52465f94bb3
	github.com/KogenAI/kogen-shaping v0.0.0-20261223014201-aa7137671cdc
	github.com/KogenAI/kogen-verification v0.0.0-20261222174148-b2e7abe926a3
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261221202234-108777201684
	github.com/KogenAI/kogen-coordinator v0.0.0-20261221181857-fcbd8e5e29bd
	github.com/KogenAI/kogen-executor v0.0.0-20261221174321-3559c334b6c8
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261221192404-6c418793570b
	github.com/KogenAI/kogen-setup v0.0.0-20261222005132-f52465f94bb3
	github.com/KogenAI/kogen-shaping v0.0.0-20261221231340-ec0f4cd5c6e2
	github.com/KogenAI/kogen-verification v0.0.0-20261221185434-f12637e409cf
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261221202234-108777201684
	github.com/KogenAI/kogen-coordinator v0.0.0-20261221181857-fcbd8e5e29bd
	github.com/KogenAI/kogen-executor v0.0.0-20261221174321-3559c334b6c8
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261221172828-f3dda0dd93cf
	github.com/KogenAI/kogen-setup v0.0.0-20261219163046-1df7bb572bdf
	github.com/KogenAI/kogen-shaping v0.0.0-20261221191046-fc5583f6b579
	github.com/KogenAI/kogen-verification v0.0.0-20261221185434-f12637e409cf
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261229173556-0e858a03589d
	github.com/KogenAI/kogen-coordinator v0.0.0-20261229094618-484851cd2d18
	github.com/KogenAI/kogen-executor v0.0.0-20261229073619-f85604898c1f
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261229171407-8805f0517a74
	github.com/KogenAI/kogen-setup v0.0.0-20261229072553-154d9ee3c093
	github.com/KogenAI/kogen-shaping v0.0.0-20261229210900-26e84a2aaa0a
	github.com/KogenAI/kogen-verification v0.0.0-20261229122156-711cbf09e66c
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

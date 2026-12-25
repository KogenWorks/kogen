module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261225134735-c05479c15f2f
	github.com/KogenAI/kogen-coordinator v0.0.0-20261223095019-c700159d74cd
	github.com/KogenAI/kogen-executor v0.0.0-20261224094109-41f6b11b2d37
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261225185619-7a181d7c0f02
	github.com/KogenAI/kogen-setup v0.0.0-20261225124739-1399ec9f25ff
	github.com/KogenAI/kogen-shaping v0.0.0-20261225171146-db50cf8ed6fc
	github.com/KogenAI/kogen-verification v0.0.0-20261225135452-aade9f3ee39c
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

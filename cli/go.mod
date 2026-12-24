module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261224131512-144fa6e06b99
	github.com/KogenAI/kogen-coordinator v0.0.0-20261223095019-c700159d74cd
	github.com/KogenAI/kogen-executor v0.0.0-20261224094109-41f6b11b2d37
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261224114830-80664bbf09c2
	github.com/KogenAI/kogen-setup v0.0.0-20261223073501-459b7b74ea8f
	github.com/KogenAI/kogen-shaping v0.0.0-20261224172431-cca8436bdb03
	github.com/KogenAI/kogen-verification v0.0.0-20261224103259-b78a07de20cc
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

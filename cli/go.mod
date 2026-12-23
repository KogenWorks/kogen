module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261223073420-67dd3fbc3267
	github.com/KogenAI/kogen-coordinator v0.0.0-20261223095019-c700159d74cd
	github.com/KogenAI/kogen-executor v0.0.0-20261223073515-eccbc3c53e66
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261223073434-926103c51342
	github.com/KogenAI/kogen-setup v0.0.0-20261223073501-459b7b74ea8f
	github.com/KogenAI/kogen-shaping v0.0.0-20261223103848-b050086fe1a5
	github.com/KogenAI/kogen-verification v0.0.0-20261223073528-0ac43018b828
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

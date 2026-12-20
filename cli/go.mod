module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261220035959-2437f5f83df9
	github.com/KogenAI/kogen-coordinator v0.0.0-20261218235808-c61f142ace45
	github.com/KogenAI/kogen-executor v0.0.0-20261219132842-7ff21945aa62
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261220195028-0a1f441fb9aa
	github.com/KogenAI/kogen-setup v0.0.0-20261219163046-1df7bb572bdf
	github.com/KogenAI/kogen-shaping v0.0.0-20261220202005-c55583b14ed6
	github.com/KogenAI/kogen-verification v0.0.0-20261219054256-69b0e80278eb
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

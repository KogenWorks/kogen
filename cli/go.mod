module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261219111203-c5347bc8da6a
	github.com/KogenAI/kogen-coordinator v0.0.0-20261218235808-c61f142ace45
	github.com/KogenAI/kogen-executor v0.0.0-20261219002629-f248f5b0e263
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261218080249-cfcf39e1afd9
	github.com/KogenAI/kogen-setup v0.0.0-20261218184557-de15daf61f9d
	github.com/KogenAI/kogen-shaping v0.0.0-20261219103010-d68dc4019542
	github.com/KogenAI/kogen-verification v0.0.0-20261219054256-69b0e80278eb
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

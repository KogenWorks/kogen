module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261212164645-4b4e2dc139fb
	github.com/KogenAI/kogen-coordinator v0.0.0-20261210135458-b61799af5ffe
	github.com/KogenAI/kogen-executor v0.0.0-20261214074208-a0967632c563
	github.com/KogenAI/kogen-loop v0.0.0
	github.com/KogenAI/kogen-review v0.0.0-20261211185904-d7d7b113e849
	github.com/KogenAI/kogen-setup v0.0.0-20261214073835-09112a2c4a9e
	github.com/KogenAI/kogen-shaping v0.0.0-20261213234327-25d9902c9db3
	github.com/KogenAI/kogen-verification v0.0.0-20261213223726-320d2e471fa2
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

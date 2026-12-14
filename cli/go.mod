module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261214105159-07a2ffe5592d
	github.com/KogenAI/kogen-coordinator v0.0.0-20261214114423-fe1e68a4da54
	github.com/KogenAI/kogen-executor v0.0.0-20261214115615-3a19d936144f
	github.com/KogenAI/kogen-loop v0.0.0
	github.com/KogenAI/kogen-review v0.0.0-20261214103610-89ba4d6ced75
	github.com/KogenAI/kogen-setup v0.0.0-20261214123105-a33e6f622643
	github.com/KogenAI/kogen-shaping v0.0.0-20261214103222-4d8ca8bd1712
	github.com/KogenAI/kogen-verification v0.0.0-20261214100656-b4dc698dacd8
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261212164645-4b4e2dc139fb
	github.com/KogenAI/kogen-coordinator v0.0.0-20261214090409-a1dd303bd008
	github.com/KogenAI/kogen-executor v0.0.0-20261214092902-1501d5f12438
	github.com/KogenAI/kogen-loop v0.0.0
	github.com/KogenAI/kogen-review v0.0.0-20261214091151-bc1c821c506f
	github.com/KogenAI/kogen-setup v0.0.0-20261211192703-92b99aaa509d
	github.com/KogenAI/kogen-shaping v0.0.0-20261214103222-4d8ca8bd1712
	github.com/KogenAI/kogen-verification v0.0.0-20261214100656-b4dc698dacd8
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261217075756-006c15c3c0c1
	github.com/KogenAI/kogen-coordinator v0.0.0-20261216214401-b9bb37f57719
	github.com/KogenAI/kogen-executor v0.0.0-20261215172347-11445071ebd4
	github.com/KogenAI/kogen-loop v0.0.0-20261215182608-9cd7de2a8726
	github.com/KogenAI/kogen-review v0.0.0-20261215183041-e6ac3b3fc590
	github.com/KogenAI/kogen-setup v0.0.0-20261215032839-3719f31dea90
	github.com/KogenAI/kogen-shaping v0.0.0-20261215190643-a5b6e7a2c794
	github.com/KogenAI/kogen-verification v0.0.0-20261214164103-898a75b1be26
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

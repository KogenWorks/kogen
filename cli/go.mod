module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20270101183117-628057965997
	github.com/KogenAI/kogen-coordinator v0.0.0-20270101210550-17d5b4544c2e
	github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156
	github.com/KogenAI/kogen-loop v0.0.0-20270101222742-997220a51864
	github.com/KogenAI/kogen-review v0.0.0-20261229171407-8805f0517a74
	github.com/KogenAI/kogen-setup v0.0.0-20261230195001-e8f18d41fb5a
	github.com/KogenAI/kogen-shaping v0.0.0-20270101083608-b1a1f4c8ea18
	github.com/KogenAI/kogen-verification v0.0.0-20261231092153-7c088da70e17
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

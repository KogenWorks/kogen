module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261215173324-9b76868eac14
	github.com/KogenAI/kogen-coordinator v0.0.0-20261214163701-58c78d64fa5a
	github.com/KogenAI/kogen-executor v0.0.0-20261215172347-11445071ebd4
	github.com/KogenAI/kogen-loop v0.0.0-20261215171823-6258bd797320
	github.com/KogenAI/kogen-review v0.0.0-20261215173038-ceb72d1ef755
	github.com/KogenAI/kogen-setup v0.0.0-20261215032839-3719f31dea90
	github.com/KogenAI/kogen-shaping v0.0.0-20261215175634-70394819fb62
	github.com/KogenAI/kogen-verification v0.0.0-20261214164103-898a75b1be26
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

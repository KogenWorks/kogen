module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261215142830-dd9e2198d2d2
	github.com/KogenAI/kogen-coordinator v0.0.0-20261214163701-58c78d64fa5a
	github.com/KogenAI/kogen-executor v0.0.0-20261215115044-894f834cd7f7
	github.com/KogenAI/kogen-loop v0.0.0
	github.com/KogenAI/kogen-review v0.0.0-20261214135102-bed61346daf2
	github.com/KogenAI/kogen-setup v0.0.0-20261215032839-3719f31dea90
	github.com/KogenAI/kogen-shaping v0.0.0-20261214135147-e799bd641fcf
	github.com/KogenAI/kogen-verification v0.0.0-20261214164103-898a75b1be26
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

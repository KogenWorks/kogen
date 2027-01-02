module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20270102101345-32df24e566a5
	github.com/KogenAI/kogen-coordinator v0.0.0-20270102041946-bf9ff0c6e9b8
	github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156
	github.com/KogenAI/kogen-loop v0.0.0-20270102034809-abda48dd6670
	github.com/KogenAI/kogen-review v0.0.0-20270102094808-f194194db179
	github.com/KogenAI/kogen-setup v0.0.0-20270102034643-fdd1e7df98ff
	github.com/KogenAI/kogen-shaping v0.0.0-20270101105606-824e69a86443
	github.com/KogenAI/kogen-verification v0.0.0-20270102130515-51da3efea2c0
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

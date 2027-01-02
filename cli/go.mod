module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20270102064039-b0140136089a
	github.com/KogenAI/kogen-coordinator v0.0.0-20270101210550-17d5b4544c2e
	github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156
	github.com/KogenAI/kogen-loop v0.0.0-20270102034809-abda48dd6670
	github.com/KogenAI/kogen-review v0.0.0-20270102051046-51ab607472f8
	github.com/KogenAI/kogen-setup v0.0.0-20270102034643-fdd1e7df98ff
	github.com/KogenAI/kogen-shaping v0.0.0-20270101105606-824e69a86443
	github.com/KogenAI/kogen-verification v0.0.0-20270102060826-4f7944b09871
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

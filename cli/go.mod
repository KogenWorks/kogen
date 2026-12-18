module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261218221310-881761c1ef0c
	github.com/KogenAI/kogen-coordinator v0.0.0-20261218203607-31a9ecb8ca74
	github.com/KogenAI/kogen-executor v0.0.0-20261218130125-d5b922bcbc37
	github.com/KogenAI/kogen-loop v0.0.0-20261215182608-9cd7de2a8726
	github.com/KogenAI/kogen-review v0.0.0-20261218080249-cfcf39e1afd9
	github.com/KogenAI/kogen-setup v0.0.0-20261218130449-ae013a65654b
	github.com/KogenAI/kogen-shaping v0.0.0-20261218140807-2e15a7802fe0
	github.com/KogenAI/kogen-verification v0.0.0-20261218080254-ab78c89028ad
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

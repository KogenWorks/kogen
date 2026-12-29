module kogen

go 1.27.2

require (
	github.com/KogenAI/kogen-build v0.0.0-20261229050055-8ce48296f4d6
	github.com/KogenAI/kogen-coordinator v0.0.0-20261229060633-4fed02c078c3
	github.com/KogenAI/kogen-executor v0.0.0-20261228184718-d7e84bfc5224
	github.com/KogenAI/kogen-loop v0.0.0-20261218080211-79cf900bae06
	github.com/KogenAI/kogen-review v0.0.0-20261229043404-cc46c21fc063
	github.com/KogenAI/kogen-setup v0.0.0-20261228230511-fbb2212d301b
	github.com/KogenAI/kogen-shaping v0.0.0-20261229054958-a80cb214dd75
	github.com/KogenAI/kogen-verification v0.0.0-20261226174521-61770df8d24a
)

require golang.org/x/text v0.43.0 // indirect

replace github.com/KogenAI/kogen-loop => ./third_party/kogen-loop

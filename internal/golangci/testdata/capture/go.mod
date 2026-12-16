module example.com/app

go 1.24

require (
	example.com/application v0.0.0
	example.org/github.com/kapetan-io/errors v0.0.0
	example.org/xerr v0.0.0
	github.com/kapetan-io/errors v0.4.0
)

replace example.org/xerr => ./third/xerr

replace example.com/application => ./third/application

replace example.org/github.com/kapetan-io/errors => ./third/lookerrors

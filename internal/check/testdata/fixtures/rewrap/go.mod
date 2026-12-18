module fixture.example/rewrap

go 1.26

require (
	fixture.example/rewrap/nested v0.0.0
	github.com/kapetan-io/errors v0.4.0
)

replace (
	fixture.example/rewrap/nested => ./nested
	github.com/kapetan-io/errors => ./third/errors
)

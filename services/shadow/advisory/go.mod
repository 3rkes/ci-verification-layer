module github.com/3rkes/ci-verification-layer/services/shadow/advisory

go 1.23

require (
	github.com/3rkes/ci-verification-layer/api/adapter v0.0.0
	github.com/3rkes/ci-verification-layer/services/shadow v0.0.0
)

replace github.com/3rkes/ci-verification-layer/api/adapter => ../../../api/adapter

replace github.com/3rkes/ci-verification-layer/services/shadow => ..

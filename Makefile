LOG ?= example.log
OUT ?= report.html

all: fmt test run

run:
	@go run . $(LOG) > $(OUT)
	@printf "now open %s\n" "$(OUT)"

test:
	@go test ./...

fmt:
	@go fmt ./...

report: run

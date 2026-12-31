LOG ?= example-logs
OUT ?= report.html

all: fmt test run

run:
	@go run . $(LOG) > $(OUT)
	@printf "now open %s\n" "$(OUT)"

test:
	@go test ./...

fmt:
	@go fmt ./...

clean:
	@rm -f $(OUT)
	@printf "removed %s\n" "$(OUT)"

example: run
r: run
report: run

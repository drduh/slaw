LOG ?= example-logs
OUT ?= report.html

GO   = go
PKG  = ./...

all: fmt test run

run:
	@$(GO) run . $(LOG) > $(OUT)
	@printf "now open %s\n" "$(OUT)"

test:
	@$(GO) test $(PKG)

fmt:
	@$(GO) fmt $(PKG)

clean:
	@rm -f $(OUT)
	@printf "removed %s\n" "$(OUT)"

example: run
r: run
report: run

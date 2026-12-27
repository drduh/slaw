LOG ?= example.log

run:
	go run . $(LOG) > report.html
	@echo "now open report.html"

report: run

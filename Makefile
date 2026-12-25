TARGETS := new input run test bench testall vet

# Allow `make run 5` as shorthand for `make run DAY=5`.
ARGDAY := $(firstword $(filter-out $(TARGETS),$(MAKECMDGOALS)))
ifneq ($(ARGDAY),)
DAY := $(ARGDAY)
$(ARGDAY): ;@:
endif

DAY ?= $(shell TZ=America/New_York date +%-d)
DD := $(shell printf "%02d" $(DAY))
DIR := days/day$(DD)

.PHONY: $(TARGETS)

new:      ## scaffold today's (or DAY=N) folder and fetch input
	@./scripts/new.sh $(DAY)

input:    ## fetch input only
	@./scripts/fetch.sh $(DAY)

run:      ## run against input.txt
	@cd $(DIR) && go run .

test:     ## run the example tests for one day
	@go test ./$(DIR)/ -v

bench:
	@go test ./$(DIR)/ -bench=. -benchmem

testall:
	@go test ./...

vet:
	@go vet ./...
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

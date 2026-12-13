# Every module of the repo: one folder with its own go.mod.
MODULES := $(patsubst %/go.mod,%,$(wildcard */go.mod))
REVIVE ?= revive

.PHONY: check test lint check-core-ttg

check: test lint check-core-ttg

test:
	@for m in $(MODULES); do (cd $$m && test -z "$$(gofmt -l .)" && go vet ./... && go test ./...) || exit 1; done

# every exported identifier documented, every package a package comment (revive.toml)
lint:
	@for m in $(MODULES); do (cd $$m && $(REVIVE) -config ../revive.toml -set_exit_status ./...) || exit 1; done

check-core-ttg:
	@sh tools/check-core-ttg.sh

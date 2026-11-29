# Everything CI runs on the tooling, for a clone. The automations themselves are
# checked with `make check`.

.PHONY: test check lint

test:
	cd tools/autoctl && go vet ./... && go test -race -count=1 ./...
	sh scripts/test-changes.sh
	sh scripts/test-automation-version.sh
	sh scripts/test-package-automation.sh

# automation.yaml, catalog.yaml, README.md, CHANGELOG.md and decisions.md of every automation.
check:
	cd tools/autoctl && go run . check $(addprefix ../../,$(wildcard automations/*/))
	cd tools/autoctl && go run . check-yanked ../../yanked.txt
	sh scripts/check-automation-list.sh

# Needs actionlint and shellcheck on the PATH.
lint:
	sh scripts/pin-actions.sh --check
	actionlint
	shellcheck -s sh scripts/*.sh

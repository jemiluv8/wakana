.PHONY: e2e-coverage
e2e-coverage:
	npm ci --prefix testing/e2e
	mkdir -p coverage
	@set -eu; \
	WAKANA_E2E_COVERAGE_DIR="$$(mktemp -d)"; \
	export WAKANA_E2E_COVERAGE_DIR; \
	trap 'rm -rf -- "$$WAKANA_E2E_COVERAGE_DIR"' EXIT; \
	go test -tags=e2e -count=1 -v ./testing/e2e; \
	go tool covdata textfmt -i="$$WAKANA_E2E_COVERAGE_DIR" -o=coverage/api-e2e.out; \
	go tool cover -func=coverage/api-e2e.out; \
	sh testing/e2e/coverage-html.sh coverage/api-e2e.out coverage/api-e2e.html

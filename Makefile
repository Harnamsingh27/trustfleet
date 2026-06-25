SHELL := /usr/bin/env bash
GOCACHE ?= /tmp/trustfleet-go-build
GOMODCACHE ?= /tmp/trustfleet-go-mod
PYTHON ?= $(shell if [ -x .venv/bin/python ]; then echo .venv/bin/python; else echo python3; fi)

.PHONY: setup certs run simulate test security-report firmware-demo clean fmt

setup:
	python3 -m venv .venv
	. .venv/bin/activate && python -m pip install --upgrade pip && pip install -r device-simulator/requirements.txt pytest
	$(MAKE) certs

certs:
	chmod +x scripts/*.sh scripts/*.py device-simulator/*.py ai-security-agent/*.py
	./scripts/setup_demo.sh

run:
	cd gateway-go && GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) go run ./cmd/gateway

simulate:
	$(PYTHON) device-simulator/simulate_devices.py --mode all

test:
	cd gateway-go && GOCACHE=$(GOCACHE) GOMODCACHE=$(GOMODCACHE) go test ./...
	$(PYTHON) -m pytest -q tests

security-report:
	$(PYTHON) ai-security-agent/ai_security_agent.py --out docs/runtime/security-report.txt

firmware-demo:
	$(PYTHON) scripts/firmware_demo.py --prepare --verify

fmt:
	cd gateway-go && gofmt -w ./cmd ./internal

clean:
	./scripts/clean.sh

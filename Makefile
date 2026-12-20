GOBIN := $(shell go env GOPATH)/bin
TEMPL  := $(GOBIN)/templ
AIR    := $(GOBIN)/air
TW     := ./bin/tailwindcss
BIN    := ./bin/site
TWV    := v4.3.0
ADDR   ?= :5173

# deploy: where the binary lives and the OpenRC service that runs it.
# OpenRC uses supervise-daemon; restart re-execs the fresh binary and
# re-reads /etc/conf.d/stevedylan-go, so env edits apply too.
DEST     := /opt/stevedylan/site
SERVICE  := stevedylan-go
PRIV     := doas

.PHONY: tools generate css build dev dev-css dev-air serve deploy clean

tools: ## install dev tools (templ, air, tailwind standalone CLI)
	go install github.com/a-h/templ/cmd/templ@v0.3.1118
	go install github.com/air-verse/air@latest
	mkdir -p bin
	@if [ -f /etc/alpine-release ]; then TW_OS=linux-x64-musl; else TW_OS=linux-x64; fi; \
	curl -fsSL https://github.com/tailwindlabs/tailwindcss/releases/latest/download/tailwindcss-$$TW_OS -o bin/tailwindcss; \
	chmod +x bin/tailwindcss

generate: ## generate templ Go code
	$(TEMPL) generate

css: ## one-shot Tailwind build
	$(TW) -i styles/tailwind.css -o assets/static/css/site.css --minify

build: generate css ## build the production binary
	go build -o $(BIN) ./cmd/site

dev: ## Tailwind watch + air (templ generate, rebuild, run -mode dev)
	$(MAKE) -j2 dev-css dev-air

dev-css:
	$(TW) -i styles/tailwind.css -o assets/static/css/site.css --watch

dev-air:
	SITE_ADDR=$(ADDR) $(AIR)

serve: build ## run the production server
	$(BIN) -mode serve

deploy: build ## build, install to /opt/stevedylan, restart the OpenRC service
	$(PRIV) install -m 755 $(BIN) $(DEST)
	$(PRIV) rc-service $(SERVICE) restart

clean:
	rm -rf bin tmp dist assets/static/css/site.css

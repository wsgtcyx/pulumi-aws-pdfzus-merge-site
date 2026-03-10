PACK := pdfzus-merge-site
PROJECT := github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site
PROVIDER := pulumi-resource-$(PACK)
PULUMI ?= $(HOME)/.pulumi/bin/pulumi
PULUMICTL ?= pulumictl
GOROOT ?= /usr/local/opt/go/libexec
PULUMI_CONFIG_PASSPHRASE ?= pdfzus-local-preview
export GOROOT
export PULUMI_CONFIG_PASSPHRASE

WEB_DIR := web
SITE_DIST := provider/site/dist
SCHEMA_FILE := provider/cmd/$(PROVIDER)/schema.json
PROVIDER_VERSION ?= 0.1.0
VERSION_GENERIC = $(shell $(PULUMICTL) convert-version --language generic --version "$(PROVIDER_VERSION)")
DIST_DIR := dist

.PHONY: build build_web provider schema codegen test test_provider test_web clean preview_local release_assets

build: provider

build_web:
	cd $(WEB_DIR) && pnpm install --frozen-lockfile
	cd $(WEB_DIR) && pnpm build
	mkdir -p $(SITE_DIST)
	rsync -a --delete $(WEB_DIR)/dist/ $(SITE_DIST)/

provider: build_web
	mkdir -p bin
	go build -o bin/$(PROVIDER) -ldflags "-X $(PROJECT)/provider.Version=$(VERSION_GENERIC)" $(PROJECT)/provider/cmd/$(PROVIDER)

schema: provider
	mkdir -p provider/cmd/$(PROVIDER)
	$(PULUMI) package get-schema $(PWD)/bin/$(PROVIDER) | jq 'del(.version)' > $(SCHEMA_FILE)

codegen: schema
	rm -rf sdk
	$(PULUMI) package gen-sdk --language nodejs $(SCHEMA_FILE) --version "$(VERSION_GENERIC)"
	$(PULUMI) package gen-sdk --language python $(SCHEMA_FILE) --version "$(VERSION_GENERIC)"
	$(PULUMI) package gen-sdk --language go $(SCHEMA_FILE) --version "$(VERSION_GENERIC)"
	$(PULUMI) package gen-sdk --language dotnet $(SCHEMA_FILE) --version "$(VERSION_GENERIC)"
	$(PULUMI) package gen-sdk --language java $(SCHEMA_FILE)

test_provider: build_web
	go test ./provider/...

test_web:
	cd $(WEB_DIR) && pnpm test:e2e

test: test_provider test_web

preview_local: provider
	cd examples/local && $(PULUMI) login --local && ($(PULUMI) stack select dev >/dev/null 2>&1 || $(PULUMI) stack init dev) && $(PULUMI) config set aws:region us-east-1 --stack dev --non-interactive && $(PULUMI) config set aws:skipCredentialsValidation true --stack dev --non-interactive && $(PULUMI) config set aws:skipMetadataApiCheck true --stack dev --non-interactive && $(PULUMI) config set aws:skipRequestingAccountId true --stack dev --non-interactive && AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1 AWS_EC2_METADATA_DISABLED=true AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy $(PULUMI) preview --stack dev --non-interactive

release_assets: codegen
	rm -rf $(DIST_DIR)
	mkdir -p $(DIST_DIR)/sdk
	cp $(SCHEMA_FILE) $(DIST_DIR)/pdfzus-merge-site-schema-v$(VERSION_GENERIC).json
	tar -czf $(DIST_DIR)/sdk/pdfzus-merge-site-nodejs-sdk-v$(VERSION_GENERIC).tar.gz -C sdk/nodejs .
	tar -czf $(DIST_DIR)/sdk/pdfzus-merge-site-python-sdk-v$(VERSION_GENERIC).tar.gz -C sdk/python .
	tar -czf $(DIST_DIR)/sdk/pdfzus-merge-site-go-sdk-v$(VERSION_GENERIC).tar.gz -C sdk/go .
	tar -czf $(DIST_DIR)/sdk/pdfzus-merge-site-dotnet-sdk-v$(VERSION_GENERIC).tar.gz -C sdk/dotnet .
	tar -czf $(DIST_DIR)/sdk/pdfzus-merge-site-java-sdk-v$(VERSION_GENERIC).tar.gz -C sdk/java .

clean:
	rm -rf bin sdk $(SITE_DIST) $(DIST_DIR)

BIN       := heynestor
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
NUMBER    := $(VERSION:v%=%)
LDFLAGS   := -s -w -X main.version=$(VERSION)
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64
DIST      ?= dist
REPO      := agardenat/heynestor
BOTTLE_MACOS := ventura
DOCS      := LICENSE README.md PROTOCOL.md
NFPM      ?= go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.47.0
TAR       := tar --owner=0 --group=0 --numeric-owner

.PHONY: build test vet cross dist notes formula

build:
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o bin/$(BIN) ./cmd/heynestor

test:
	go test -race ./...

vet:
	go vet ./...

cross:
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=; [ "$$os" = windows ] && ext=.exe; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' -o bin/$${os}_$${arch}/$(BIN)$$ext ./cmd/heynestor || exit 1; \
	done

dist: cross
	@mkdir -p $(DIST)
	@test -z "$$(ls -A $(DIST))" || { echo "$(DIST) n'est pas vide"; exit 1; }
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; \
		if [ "$$os" = windows ]; then zip -q -X -j $(DIST)/$(BIN)_$(NUMBER)_$${os}_$${arch}.zip bin/$${os}_$${arch}/$(BIN).exe $(DOCS) || exit 1; continue; fi; \
		case $$p in darwin/arm64) tag=arm64_$(BOTTLE_MACOS);; darwin/amd64) tag=$(BOTTLE_MACOS);; linux/arm64) tag=arm64_linux;; linux/amd64) tag=x86_64_linux;; esac; \
		$(TAR) -czf $(DIST)/$(BIN)_$(NUMBER)_$${os}_$${arch}.tar.gz $(DOCS) -C bin/$${os}_$${arch} $(BIN) || exit 1; \
		$(TAR) --transform 's|^|$(BIN)/$(NUMBER)/bin/|' -czf $(DIST)/$(BIN)-$(NUMBER).$$tag.bottle.tar.gz -C bin/$${os}_$${arch} $(BIN) || exit 1; \
	done
	@for arch in amd64 arm64; do for f in deb rpm; do \
		PKG_ARCH=$$arch VERSION=$(NUMBER) $(NFPM) package --config packaging/nfpm.yaml --packager $$f --target $(DIST)/ || exit 1; \
	done; done
	cd $(DIST) && sha256sum *.tar.gz *.zip *.deb *.rpm > SHA256SUMS

notes:
	@awk -v h='## [$(NUMBER)]' 'index($$0, h) == 1 { p = 1; f = 1; next } /^## \[/ { p = 0 } p { print } END { exit !f }' CHANGELOG.md

formula:
	@sum() { awk -v f="$$1" '$$2 == f { print $$1; n++ } END { exit n != 1 }' $(DIST)/SHA256SUMS; }; \
	src() { sum "$(BIN)_$(NUMBER)_$$1.tar.gz"; }; \
	bottle() { sum "$(BIN)-$(NUMBER).$$1.bottle.tar.gz"; }; \
	s1=$$(src darwin_arm64) && s2=$$(src darwin_amd64) && s3=$$(src linux_arm64) && s4=$$(src linux_amd64) && \
	b1=$$(bottle arm64_$(BOTTLE_MACOS)) && b2=$$(bottle $(BOTTLE_MACOS)) && b3=$$(bottle arm64_linux) && b4=$$(bottle x86_64_linux) && \
	sed -e "s|@VERSION@|$(NUMBER)|g" -e "s|@REPO@|$(REPO)|g" -e "s|@BOTTLE_MACOS@|$(BOTTLE_MACOS)|g" \
		-e "s|@SHA256_DARWIN_ARM64@|$$s1|" -e "s|@SHA256_DARWIN_AMD64@|$$s2|" \
		-e "s|@SHA256_LINUX_ARM64@|$$s3|" -e "s|@SHA256_LINUX_AMD64@|$$s4|" \
		-e "s|@BOTTLE_DARWIN_ARM64@|$$b1|" -e "s|@BOTTLE_DARWIN_AMD64@|$$b2|" \
		-e "s|@BOTTLE_LINUX_ARM64@|$$b3|" -e "s|@BOTTLE_LINUX_AMD64@|$$b4|" \
		packaging/homebrew/heynestor.rb.in > $(DIST)/$(BIN).rb

.PHONY: build build-windows build-arm64 dist clean

VERSION := $(shell sed -n 's/^const Version = "\(.*\)"$$/\1/p' internal/tidy/tidy.go)
DISTDIR := dist

build:
	go build -o tidy-exif ./cmd/tidy-exif

# Two Windows binaries from one engine: tidy-exif-cli.exe is the console CLI;
# tidy-exif.exe is the right-click app, -H=windowsgui so no console window
# flashes when Explorer starts it. Released as tidy-exif-setup-<v>.exe, it
# installs itself (a bare launch under a name with "setup" in it).
build-windows:
	GOOS=windows GOARCH=amd64 go build -o tidy-exif-cli.exe ./cmd/tidy-exif
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H=windowsgui" -o tidy-exif.exe ./cmd/tidy-exif-win

build-arm64:
	GOOS=linux GOARCH=arm64 go build -o tidy-exif-arm64 ./cmd/tidy-exif

# Package binaries with LICENSE and README for distribution. Linux: tar.gz;
# Windows: one zip holding the right-click app as tidy-exif-setup-<v>.exe
# (double-click to install) and the CLI, so the licence and README travel
# with the installer (winkit's release shape). Named with the version from
# internal/tidy/tidy.go.
dist: build build-windows build-arm64
	rm -rf $(DISTDIR)
	mkdir -p $(DISTDIR)/tidy-exif-$(VERSION)-linux-amd64
	cp tidy-exif LICENSE README.md $(DISTDIR)/tidy-exif-$(VERSION)-linux-amd64/
	tar -C $(DISTDIR) -czf $(DISTDIR)/tidy-exif-$(VERSION)-linux-amd64.tar.gz tidy-exif-$(VERSION)-linux-amd64
	mkdir -p $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64
	cp tidy-exif-arm64 $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64/tidy-exif
	cp LICENSE README.md $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64/
	tar -C $(DISTDIR) -czf $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64.tar.gz tidy-exif-$(VERSION)-linux-arm64
	mkdir -p $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64
	cp tidy-exif.exe $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/tidy-exif-setup-$(VERSION).exe
	cp tidy-exif-cli.exe LICENSE README.md $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/
	cd $(DISTDIR) && zip -qrX tidy-exif-$(VERSION)-windows-amd64.zip tidy-exif-$(VERSION)-windows-amd64
	rm -rf $(DISTDIR)/tidy-exif-$(VERSION)-linux-amd64 $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64 $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64
	@echo "Created:"
	@ls -1 $(DISTDIR)/*.tar.gz $(DISTDIR)/*.zip

clean:
	rm -f tidy-exif tidy-exif.exe tidy-exif-cli.exe tidy-exifw.exe tidy-exif-arm64
	rm -rf $(DISTDIR)

.PHONY: build build-windows build-arm64 dist clean

VERSION := $(shell sed -n 's/^const Version = "\(.*\)"$$/\1/p' internal/tidy/tidy.go)
DISTDIR := dist

build:
	go build -o tidy-exif ./cmd/tidy-exif

# Two Windows binaries from one engine (like python.exe / pythonw.exe):
# tidy-exif.exe is the console CLI; tidy-exifw.exe is the right-click app,
# -H=windowsgui so no console window flashes when Explorer starts it.
build-windows:
	GOOS=windows GOARCH=amd64 go build -o tidy-exif.exe ./cmd/tidy-exif
	GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H=windowsgui" -o tidy-exifw.exe ./cmd/tidy-exif-win

build-arm64:
	GOOS=linux GOARCH=arm64 go build -o tidy-exif-arm64 ./cmd/tidy-exif

# Package binaries with LICENSE and README for distribution.
# Linux: tar.gz, Windows: zip. Named with the version from main.go.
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
	cp tidy-exif.exe tidy-exifw.exe packaging/install.bat packaging/uninstall.bat $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/
	sed "s/@VERSION@/$(VERSION)/" packaging/README.txt >$(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/README.txt
	cp LICENSE $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/LICENSE.txt
	# Text files beside an .exe are read in Notepad: CRLF.
	for f in $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/*.txt $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64/*.bat; do sed -i 's/\r$$//; s/$$/\r/' "$$f"; done
	cd $(DISTDIR) && zip -qr tidy-exif-$(VERSION)-windows-amd64.zip tidy-exif-$(VERSION)-windows-amd64
	rm -rf $(DISTDIR)/tidy-exif-$(VERSION)-linux-amd64 $(DISTDIR)/tidy-exif-$(VERSION)-linux-arm64 $(DISTDIR)/tidy-exif-$(VERSION)-windows-amd64
	@echo "Created:"
	@ls -1 $(DISTDIR)/*.tar.gz $(DISTDIR)/*.zip

clean:
	rm -f tidy-exif tidy-exif.exe tidy-exifw.exe tidy-exif-arm64
	rm -rf $(DISTDIR)

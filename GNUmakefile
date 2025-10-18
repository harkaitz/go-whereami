.SUFFIXES:
.PHONY: all clean install check

PROJECT   =whereami
VERSION   =1.0.0
PREFIX    =/usr/local
TOOLCHAINS=noarch
BUILDDIR ?=.build
UNAME_S  ?=$(shell uname -s)
EXE      ?=$(shell uname -s | awk '/Windows/ || /MSYS/ || /CYG/ { print ".exe" }')

all:
clean:
install:
check:
## -- BLOCK:go --
.PHONY: all-go install-go clean-go $(BUILDDIR)/whereami$(EXE)
all: all-go
install: install-go
clean: clean-go
all-go: $(BUILDDIR)/whereami$(EXE)
install-go:
	install -d $(DESTDIR)$(PREFIX)/bin
	install -c -m 755 $(BUILDDIR)/whereami$(EXE) $(DESTDIR)$(PREFIX)/bin
clean-go:
	rm -f $(BUILDDIR)/whereami$(EXE)
##
$(BUILDDIR)/whereami$(EXE): $(GO_DEPS)
	mkdir -p $(BUILDDIR)
	go build -o $@ $(GO_CONF) ./cmd/whereami
## -- BLOCK:go --

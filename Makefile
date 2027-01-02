# Makefile for gpython.
#
# Every binary this Makefile produces lands in bin/. Nothing is written
# outside bin/ except the generated Go sources, which are tracked in git.
#
# The external generator tools (stringer, goyacc) are installed into
# bin/tools/ so that a build never depends on what happens to be on $PATH.
#
# Run `make help` for the list of targets.

SHELL := /bin/sh

# The repository root. Every path in this Makefile is derived from it, so a
# target that changes directory does not break the paths that follow.
ROOT := $(patsubst %/,%,$(dir $(abspath $(lastword $(MAKEFILE_LIST)))))

# ---------------------------------------------------------------- variables

MODULE      := github.com/go-python/gpython
BIN         := $(ROOT)/bin
TOOLS       := $(BIN)/tools
GO          ?= go
GOFLAGS     ?=
TAGS        ?= -tags=ci
COVERPKG    ?= -coverpkg=$(MODULE)/...
# The CPython interpreter of the target version. It is the oracle for the
# differential harness and for generate-testdata. python3.15 is preferred
# when it is installed; otherwise fall back to python3 so that `make help`
# and the build targets still work on a host without it.
PYTHON      ?= $(shell if command -v python3.15 >/dev/null 2>&1; then echo python3.15; else echo python3; fi)

# The tools the code generators need. Pinned so a regeneration is
# reproducible rather than depending on whatever is newest.
STRINGER_PKG := golang.org/x/tools/cmd/stringer@v0.53.0
GOYACC_PKG   := golang.org/x/tools/cmd/goyacc@v0.53.0

STRINGER := $(TOOLS)/stringer
GOYACC   := $(TOOLS)/goyacc

# The licence header every generated file in this repository carries.
LICENSE_HEADER := $(BIN)/.license-header.txt

# The packages that build a binary. Every native Go command under cmd/ is in
# CMDS and `make build` builds all of them into bin/<name>; a single one is
# built by its path, for example `make bin/freeze`. cmd/web is js/wasm only
# (its own Makefile, phase 79) and the two carried Python benchmarks
# (cmd/importbench, cmd/var-access-benchmark) are scripts with Go sha256
# tests, not binaries.
MAIN_PKG    := ./cmd/gpython
CMDS        := gpython testparser pegen tokcmp ci freeze freezemodule \
               genlibembed generate-token generate-sre-constants \
               generate-re-casefix generate-stdlib-module-names \
               parse-html5-entities makeunicodedata
BIN_CMDS    := $(addprefix $(BIN)/,$(CMDS))

# Every Go source in the repository is a prerequisite of every binary, so a
# stale binary is rebuilt when any source changes.
GO_SOURCES  := $(shell find . -name '*.go' -not -path './bin/*' 2>/dev/null)

# The Go packages that make up the module.
GOPKGS := ./...

# ------------------------------------------------------------------ helpers

.PHONY: help
help: ## Show this help
	@echo "gpython - make targets"
	@echo ""
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "All binaries are written to $(BIN)/."

# ------------------------------------------------------------------- build

.PHONY: all
all: build ## Build everything (default)

.PHONY: build
build: $(BIN_CMDS) ## Build every command binary into bin/

# One rule for every command in CMDS: bin/<name> comes from ./cmd/<name>.
$(BIN_CMDS): $(BIN)/%: $(GO_SOURCES) go.mod go.sum
	@mkdir -p $(BIN)
	$(GO) build $(GOFLAGS) -o $@ ./cmd/$*

.PHONY: commands
commands: ## List the command binaries that make build produces
	@for c in $(CMDS); do echo "  $(BIN)/$$c"; done

.PHONY: pegen
pegen: $(BIN)/pegen ## Build bin/pegen (the Go pegen grammar front end)

.PHONY: install
install: ## Install the gpython binary into GOBIN
	$(GO) install $(GOFLAGS) $(TAGS) $(GOPKGS)

.PHONY: cross
cross: ## Cross compile gpython for linux, darwin and windows into bin/
	@mkdir -p $(BIN)
	@for os in linux darwin windows; do \
		for arch in amd64 386 arm64; do \
			ext=""; [ "$$os" = "windows" ] && ext=".exe"; \
			echo "  $(GO) build $$os/$$arch -> $(BIN)/gpython-$$os-$$arch$$ext"; \
			$(GO) build $(GOFLAGS) -o $(BIN)/gpython-$$os-$$arch$$ext $(MAIN_PKG) || exit 1; \
		done; \
	done

.PHONY: clean
clean: ## Remove the built binaries (keeps bin/tools)
	rm -f $(BIN_CMDS) $(BIN)/gpython-*
	rm -rf $(BIN)/dist

.PHONY: distclean
distclean: clean ## Remove the built binaries AND the installed tools
	rm -rf $(TOOLS) $(BIN)/.license-header.txt

# -------------------------------------------------------------------- test

.PHONY: test
test: ## Run the test suite
	$(GO) test $(TAGS) $(GOFLAGS) $(GOPKGS)

.PHONY: test-race
test-race: ## Run the test suite with the race detector
	$(GO) test $(TAGS) $(GOFLAGS) -race $(GOPKGS)

.PHONY: test-386
test-386: ## Run the test suite for 32-bit x86
	GOARCH=386 $(GO) test $(TAGS) $(GOFLAGS) $(GOPKGS)

.PHONY: test-ci
test-ci: ## Run the test suite the way CI does, with coverage
	$(GO) run ./cmd/ci $(TAGS) -race $(COVERPKG)

.PHONY: cover
cover: ## Run the tests and report coverage
	$(GO) test $(TAGS) $(COVERPKG) -coverprofile=$(BIN)/cover.out $(GOPKGS)
	$(GO) tool cover -func=$(BIN)/cover.out

.PHONY: bench
bench: ## Run the benchmarks
	$(GO) test $(TAGS) -bench=. -benchmem $(GOPKGS)

.PHONY: difftest
difftest: $(BIN)/gpython ## Run the differential test suite (needs CPython 3.15)
	GPYTHON=$(BIN)/gpython $(PYTHON) py3test.py

# ------------------------------------------------------------------- check

.PHONY: check
check: fmt-check vet staticcheck test ## Run every check CI runs

.PHONY: fmt
fmt: ## Format the Go sources
	gofmt -w -s .

.PHONY: fmt-check
fmt-check: ## Fail if any Go source is not gofmt clean
	@out="$$(gofmt -l -s . 2>&1)"; \
	if [ -n "$$out" ]; then \
		echo "These files are not gofmt clean:"; echo "$$out"; exit 1; \
	fi

.PHONY: vet
vet: ## Run go vet
	$(GO) vet $(GOPKGS)

.PHONY: staticcheck
staticcheck: $(TOOLS)/staticcheck ## Run staticcheck (installed into bin/tools)
	$(abspath $(TOOLS)/staticcheck) ./...

# ------------------------------------------------------------------- tools

$(TOOLS):
	@mkdir -p $(TOOLS)

.PHONY: tools
tools: $(STRINGER) $(GOYACC) ## Install the external generator tools into bin/tools

$(STRINGER): | $(TOOLS)
	GOBIN=$(abspath $(TOOLS)) $(GO) install $(STRINGER_PKG)

$(GOYACC): | $(TOOLS)
	GOBIN=$(abspath $(TOOLS)) $(GO) install $(GOYACC_PKG)

$(TOOLS)/staticcheck: | $(TOOLS)
	GOBIN=$(abspath $(TOOLS)) $(GO) install honnef.co/go/tools/cmd/staticcheck@v0.8.2

.PHONY: tools-list
tools-list: ## Show the generator tools and whether they are installed
	@for t in $(STRINGER) $(GOYACC) $(TOOLS)/staticcheck; do \
		if [ -x "$$t" ]; then echo "  installed    $$t"; \
		else echo "  NOT INSTALLED  $$t"; fi; \
	done

# -------------------------------------------------------------- generators

$(LICENSE_HEADER):
	@mkdir -p $(BIN)
	@printf '%s\n' \
		'// Copyright 2018 The go-python Authors.  All rights reserved.' \
		'// Use of this source code is governed by a BSD-style' \
		'// license that can be found in the LICENSE file.' \
		'' > $@

# Prepend the licence header to a generated file. The generators do not
# emit it, but every tracked generated file in this repository has it.
# FILES is a space separated list of paths relative to $(ROOT).
.PHONY: _add-license
_add-license: $(LICENSE_HEADER)
	@for f in $(FILES); do \
		p="$(ROOT)/$$f"; \
		if [ ! -f "$$p" ]; then echo "no such file: $$f" >&2; exit 1; fi; \
		if head -1 "$$p" | grep -q '^// Copyright'; then \
			echo "  $$f: licence header already present"; \
		else \
			tmp="$$p.tmp"; \
			cat $(LICENSE_HEADER) "$$p" > "$$tmp"; \
			mv "$$tmp" "$$p"; \
			echo "  $$f: licence header added"; \
		fi; \
	done

# Phase 95 tools in cmd/ are Python-free and network-free generators, so they
# run as part of `make generate`. generate-importlib is NOT in this aggregate
# because it needs a CPython 3.15 interpreter; run it explicitly when the
# carried importlib changes. generate-unicodedata is also explicit: it needs a
# local UCD data directory via UCD_DATA and must never fall back to the network.
.PHONY: generate
generate: generate-arithmetic generate-grammar generate-stringer generate-libembed generate-pegen-parser generate-token generate-sre-constants generate-re-casefix generate-stdlib-module-names generate-html5-entities ## Run every Python-free code generator

.PHONY: generate-libembed
generate-libembed: ## Regenerate embed.go (one //go:embed all:Lib directive) from the carried Lib tree
	@echo "  embed.go"
	@cd $(ROOT) && $(GO) run ./cmd/genlibembed -o embed.go

.PHONY: generate-token
generate-token: ## Regenerate internal/parser/token_table_gen.go from Grammar/Tokens
	@echo "  internal/parser/token_table_gen.go"
	@cd $(ROOT) && $(GO) run ./cmd/generate-token go -tokens Grammar/Tokens -go-out internal/parser/token_table_gen.go

.PHONY: generate-sre-constants
generate-sre-constants: ## Regenerate internal/stdlib/sre/constants_gen.go from Lib/re/_constants.py
	@echo "  internal/stdlib/sre/constants_gen.go"
	@cd $(ROOT) && $(GO) run ./cmd/generate-sre-constants -in Lib/re/_constants.py -out internal/stdlib/sre/constants_gen.go

.PHONY: generate-re-casefix
generate-re-casefix: ## Regenerate/check Lib/re/_casefix.py and internal/stdlib/sre/casefix_gen.go
	@echo "  Lib/re/_casefix.py, internal/stdlib/sre/casefix_gen.go"
	@cd $(ROOT) && $(GO) run ./cmd/generate-re-casefix -out Lib/re/_casefix.py -go-out internal/stdlib/sre/casefix_gen.go

.PHONY: generate-stdlib-module-names
generate-stdlib-module-names: ## Regenerate internal/stdlib/sys/stdlib_module_names_gen.go from Lib/
	@echo "  internal/stdlib/sys/stdlib_module_names_gen.go"
	@cd $(ROOT) && $(GO) run ./cmd/generate-stdlib-module-names -lib Lib -out internal/stdlib/sys/stdlib_module_names_gen.go

.PHONY: generate-html5-entities
generate-html5-entities: ## Patch Lib/html/entities.py from the pinned entities.json snapshot (writes only on change)
	@echo "  Lib/html/entities.py"
	@cd $(ROOT) && $(GO) run ./cmd/parse-html5-entities -json cmd/parse-html5-entities/testdata/entities.json -file Lib/html/entities.py -patch

UCD_DATA ?=
.PHONY: generate-unicodedata
generate-unicodedata: ## Regenerate internal/stdlib/unicodedata from local UCD data (needs UCD_DATA=DIR; no network)
	@if [ -z "$(UCD_DATA)" ]; then \
		echo "generate-unicodedata needs a local UCD data directory: make generate-unicodedata UCD_DATA=/path/to/ucd" >&2; \
		exit 1; \
	fi
	@echo "  internal/stdlib/unicodedata"
	@cd $(ROOT) && $(GO) run ./cmd/makeunicodedata -data "$(UCD_DATA)" -out internal/stdlib/unicodedata

.PHONY: generate-importlib
generate-importlib: ## Regenerate internal/importlib/sources.go from CPython 3.15's importlib package
	@echo "  internal/importlib/sources.go"
	@cd $(ROOT)/internal/importlib && $(GO) run gen_importlib.go -python $(PYTHON) -o sources.go
	@gofmt -w -s $(ROOT)/internal/importlib/sources.go

.PHONY: generate-arithmetic
generate-arithmetic: ## Regenerate internal/pytypes/arithmetic.go and arithmetic_compare.go
	@echo "  internal/pytypes/arithmetic.go"
	@echo "  internal/pytypes/arithmetic_compare.go"
	@cd $(ROOT)/internal/pytypes && $(GO) run gen.go
	@gofmt -w -s $(ROOT)/internal/pytypes/arithmetic.go $(ROOT)/internal/pytypes/arithmetic_compare.go
	@$(MAKE) --no-print-directory _add-license "FILES=internal/pytypes/arithmetic.go internal/pytypes/arithmetic_compare.go"

.PHONY: generate-grammar
generate-grammar: $(GOYACC) ## Regenerate internal/parser/y.go from internal/parser/grammar.y
	@echo "  internal/parser/y.go"
	@cd $(ROOT)/internal/parser && $(abspath $(GOYACC)) -v y.output grammar.y
	@gofmt -w -s $(ROOT)/internal/parser/y.go
	@$(MAKE) --no-print-directory _add-license FILES=internal/parser/y.go

# The Go pegen generator rewrites internal/pegen/metagrammar_gen.go from
# Grammar/metagrammar.gram and internal/parser/parser_gen.go from
# Grammar/python.gram with Grammar/Tokens, the same two commands as the
# go:generate entries in internal/pegen/meta.go and internal/parser/parser.go.
# internal/parser/parser_gen.go is the production parser; the goyacc
# grammar.y/y.go stay in the tree as the oracle (ParseGoyacc/ParseStringGoyacc).
.PHONY: generate-pegen-parser
generate-pegen-parser: ## Regenerate the pegen-generated parsers with the Go pegen
	@echo "  internal/pegen/metagrammar_gen.go"
	@cd $(ROOT)/internal/pegen && $(GO) run ../../cmd/pegen generate -pkg pegen -memo-all -o metagrammar_gen.go ../../Grammar/metagrammar.gram
	@echo "  internal/parser/parser_gen.go"
	@cd $(ROOT)/internal/parser && $(GO) run ../../cmd/pegen generate -pkg parser -o parser_gen.go ../../Grammar/python.gram ../../Grammar/Tokens

.PHONY: generate-stringer
generate-stringer: $(STRINGER) ## Regenerate the stringer files
	@echo "  internal/symtable/stringer.go"
	@cd $(ROOT)/internal/symtable && $(abspath $(STRINGER)) -type=Scope,BlockType -output stringer.go
	@gofmt -w -s $(ROOT)/internal/symtable/stringer.go
	@$(MAKE) --no-print-directory _add-license FILES=internal/symtable/stringer.go
	@echo "  internal/vm/stringer.go"
	@cd $(ROOT)/internal/vm && $(abspath $(STRINGER)) -type=vmStatus,OpCode -output stringer.go
	@gofmt -w -s $(ROOT)/internal/vm/stringer.go
	@$(MAKE) --no-print-directory _add-license FILES=internal/vm/stringer.go

# The ASDL generator turns ast/Python.asdl into ast/Python-ast.go.
# The name follows the ASDL module name, so it is not a fixed path.
.PHONY: generate-asdl
generate-asdl: ## Regenerate the AST from ast/Python.asdl
	@echo "  ast/Python-ast.go"
	@cd $(ROOT)/ast && $(PYTHON) asdl_go.py Python.asdl
	@$(MAKE) --no-print-directory _add-license FILES=ast/Python-ast.go

# The golden test data is generated by CPython, not by gpython. These
# targets therefore need a CPython interpreter of the right version and
# they must never be run against gpython's own output.
.PHONY: generate-testdata
generate-testdata: ## Regenerate the golden test data (needs CPython 3.15)
	@echo "  internal/compile/compile_data_test.go"
	@cd internal/compile && $(PYTHON) make_compile_test.py
	@echo "  internal/symtable/symtable_data_test.go"
	@cd internal/symtable && $(PYTHON) make_symtable_test.py
	@echo "  internal/parser/grammar_data_test.go"
	@cd internal/parser && $(PYTHON) make_grammar_test.py

.PHONY: generate-check
generate-check: ## Regenerate everything and show what changed
	@$(MAKE) --no-print-directory generate
	@git status --short
	@echo ""
	@echo "Review the diff. If the golden data changed, it must be regenerated"
	@echo "from CPython, never from gpython's own output."

# ------------------------------------------------------------------ misc

.PHONY: run
run: $(BIN)/gpython ## Build and run gpython
	@$(BIN)/gpython

.PHONY: version
version: ## Print the version
	@$(GO) run $(MAIN_PKG) --version 2>/dev/null || cat $(ROOT)/cmd/gpython/version.go

.PHONY: tree
tree: ## Show the package layout
	@$(GO) list ./... | sed 's|$(MODULE)|.|'

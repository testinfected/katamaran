#!/usr/bin/env just --justfile
set default-script := true
set lazy := true
set unstable := true

_:
    just --list

# Lint the knowledge bundle
lint:
    okf validate knowledge --strict
    rumdl check knowledge

# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.1] - 2026-07-13

### Fixed
- CI/release `go generate` failed with `llvm-strip: executable file not found`; ubuntu-latest ships clang but not the llvm package. Install `llvm` explicitly.

## [1.0.0] - 2026-07-13

### Added
- Initial stable release. Kernel-level observability with zero application overhead.
- Test suite covering the package's core behavior.

### Note
- Building requires running `go generate ./...` first (needs clang/LLVM to compile `bpf/process.c` via bpf2go); the generated `.o` is gitignored and not committed.

# asciidoc-antora-ls

A Go-based Language Server Protocol (LSP) implementation for AsciiDoc with Antora support.

## Features

This language server provides IDE-like features for AsciiDoc files, with special support for Antora documentation projects:

### AsciiDoc Features
- **Document Synchronization**: Real-time document tracking and updates
- **Hover Information**: Contextual information for headings, attributes, and includes
- **Code Completion**: Intelligent completions for:
  - Document attributes (`:toc:`, `:author:`, etc.)
  - Block delimiters (example blocks, sidebar blocks, listing blocks)
  - Inline macros (`xref:`, `include::`)
- **Document Symbols**: Navigate document structure through headings
- **Go to Definition**: Resolve a page path from an `xref:` on the current line.

### Antora Features

The server suggests Antora attributes and cross-reference templates. Definition
lookup is path-based, not a full Antora content catalog:

- `xref:page.adoc[]` points to a file beside the current document.
- `xref:component::page.adoc[]` points to `../component/pages/page.adoc`
  relative to the document directory.

These are candidate paths; the server does not check whether the file exists.
Resolving versioned components, module IDs, section anchors and include
targets is not implemented.

## Installation

### From Source

Use Go 1.24.11 or later (see [go.mod](go.mod)). If you don't have Make,
run `go build -o bin/asciidoc-antora-ls ./cmd/asciidoc-antora-ls`.

```bash
# Clone the repository
git clone https://github.com/bovinemagnet/asciidoc-antora-ls.git
cd asciidoc-antora-ls

# Build the binary
make build

# Override the version embedded in the binary
make build VERSION=1.2.3

# Install to GOBIN (normally the bin directory under GOPATH)
make install
```

### Binary Release

If the [releases page](https://github.com/bovinemagnet/asciidoc-antora-ls/releases)
is empty, build from source above. Otherwise download the archive and
`checksums.txt` from the same release.
Choose the archive matching your platform:

| Platform | Archive suffix |
| --- | --- |
| macOS Apple silicon | `darwin_arm64.tar.gz` |
| macOS Intel | `darwin_amd64.tar.gz` |
| Linux x86-64 | `linux_amd64.tar.gz` |
| Linux ARM64 | `linux_arm64.tar.gz` |
| Windows x86-64 | `windows_amd64.zip` |

Verify the archive against `checksums.txt`, extract it, and place
`asciidoc-antora-ls` (or `asciidoc-antora-ls.exe`) somewhere on your `PATH`.
Run `asciidoc-antora-ls --version` to confirm the installed release and its
source revision.

## Usage

The language server communicates via JSON-RPC over stdin/stdout, following the Language Server Protocol specification.

### Running the Server

```bash
./bin/asciidoc-antora-ls --stdio
```

The server uses stdio by default; `--stdio` is accepted for editor compatibility.
Run `--version` to print the build version. Use `--log-file <path>` to capture
diagnostics and `--log-level error|info|debug` to control verbosity. The default
`info` level suppresses high-frequency document-change messages.

### Editor Integration

Put the directory containing the binary on your `PATH` and check that
`asciidoc-antora-ls --version` works from the environment used by your editor.

#### VS Code

VS Code needs a [language client extension](https://code.visualstudio.com/api/language-extensions/language-server-extension-guide)
to launch a language server. This repository does not provide an extension
or register an `asciidoc.languageServer` setting. If using a configurable LSP
client, select the `asciidoc` language, the `asciidoc-antora-ls` executable
and the `--stdio` argument.

#### Neovim

With Neovim 0.10 or later, put this in
`after/ftplugin/asciidoc.lua` under your Neovim configuration directory.
It uses the built-in LSP client; no plugin is needed.

```lua
vim.lsp.start({
  name = 'asciidoc-antora-ls',
  cmd = { 'asciidoc-antora-ls', '--stdio' },
  root_dir = vim.fs.root(0, { 'antora.yml', '.git' }) or vim.fn.expand('%:p:h'),
})
```

Open an `.adoc` file, check that `:set filetype?` reports `asciidoc`, then
run `:lua vim.lsp.buf.document_symbol()` to list the document headings.

#### Emacs

Using `lsp-mode`:

```elisp
(require 'lsp-mode)

(add-to-list 'lsp-language-id-configuration '(asciidoc-mode . "asciidoc"))

(lsp-register-client
 (make-lsp-client :new-connection (lsp-stdio-connection "/path/to/asciidoc-antora-ls")
                  :major-modes '(asciidoc-mode)
                  :server-id 'asciidoc-antora-ls))
```

## Development

### Building

```bash
# Build the binary
make build

# Build and run
make run
```

### Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage
```

### Linting

```bash
# Run go vet
make vet

# Format code
make fmt

# Run both
make lint
```

## Project Structure

- [cmd/asciidoc-antora-ls](cmd/asciidoc-antora-ls/) — executable and CLI flags
- [pkg/asciidoc](pkg/asciidoc/) — AsciiDoc parsing and editing features
- [pkg/antora](pkg/antora/) — Antora completions and page references
- [pkg/lsp](pkg/lsp/) — JSON-RPC server and integration tests
- [pkg/position](pkg/position/) — LSP character position encodings
- [examples](examples/) — sample documents

## LSP Capabilities

The server implements the following LSP capabilities:

- `textDocument/didOpen` - Document opened notification
- `textDocument/didChange` - Document changed notification
- `textDocument/didSave` - Document saved notification
- `textDocument/didClose` - Document closed notification
- `textDocument/hover` - Hover information provider
- `textDocument/completion` - Completion provider
- `textDocument/definition` - Go to definition provider
- `textDocument/documentSymbol` - Document symbols provider

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built using the [sourcegraph/jsonrpc2](https://github.com/sourcegraph/jsonrpc2) library
- LSP protocol types from [go.lsp.dev/protocol](https://pkg.go.dev/go.lsp.dev/protocol)
- Inspired by the [Language Server Protocol](https://microsoft.github.io/language-server-protocol/) specification

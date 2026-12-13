# simplecli

A simple CLI tool to test automated deployments. It prints basic information
about the system it runs on.

## Install

Homebrew (macOS and Linux):

```sh
brew install --cask jgrecu/simplecli/simplecli
```

Docker:

```sh
docker run --rm ghcr.io/jgrecu/simplecli:latest
```

Prebuilt archives and `.deb`, `.rpm` and Arch Linux packages are available on
the [releases page](https://github.com/jgrecu/simplecli/releases).

## Usage

Run without arguments to print system information:

```console
$ simplecli
Operating System: darwin
Architecture: arm64
Number of CPUs: 10
Version: 1.0.11-beta
Go Version: go1.27.5
```

`Version` is the simplecli release; `Go Version` is the Go toolchain it was
built with.

### Flags

| Flag | Description |
|---|---|
| `--version`, `-v` | Print the simplecli version and exit. |

```console
$ simplecli --version
simplecli 1.0.11-beta
```

An unknown flag prints an error and exits with status 2.

Builds made without GoReleaser (for example `go build` or `go run`) report
the version as `dev`.

## Verifying releases

Release checksums and container images are signed keylessly with
[cosign](https://github.com/sigstore/cosign). To verify a release:

```sh
cosign verify-blob \
  --certificate-identity 'https://github.com/jgrecu/simplecli/.github/workflows/release.yaml@refs/tags/<tag>' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' \
  --bundle checksums.txt.sigstore.json checksums.txt
sha256sum --ignore-missing -c checksums.txt
```

To verify an image:

```sh
cosign verify ghcr.io/jgrecu/simplecli:<version> \
  --certificate-identity 'https://github.com/jgrecu/simplecli/.github/workflows/release.yaml@refs/tags/v<version>' \
  --certificate-oidc-issuer 'https://token.actions.githubusercontent.com'
```

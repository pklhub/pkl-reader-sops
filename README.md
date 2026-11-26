# pkl-reader-sops

A Pkl external resource reader for local [SOPS](https://getsops.io/) files.

## Install

Download the archive for your platform from [GitHub Releases](https://github.com/pklhub/pkl-reader-sops/releases). Releases include macOS (`Darwin`) and Linux builds for `x86_64` (amd64) and `arm64`, plus SHA-256 checksums. Extract `pkl-reader-sops` and place it on `PATH`.

The reader requires Pkl 0.27 or later and the SOPS CLI with the `decrypt` subcommand on `PATH`. Configure decryption keys for SOPS as you would for a direct CLI invocation.

To build from a checkout, run the following with Go 1.22.1 or later.

```sh
go install .
```

Run this from the repository checkout and ensure the Go binary directory is on `PATH`.

## Usage

```pkl
databasePassword = read("sops://config/secrets.enc.yaml#/database/password").text
decryptedYaml = read("sops://config/secrets.enc.yaml").text
```

```sh
pkl eval config.pkl --external-resource-reader sops=pkl-reader-sops
```

You can also register the executable in `PklProject`.

```pkl
evaluatorSettings {
  externalResourceReaders {
    ["sops"] {
      executable = "pkl-reader-sops"
    }
  }
}
```

Use `sops://config/secrets.enc.yaml` for a path relative to the reader's working directory or `sops:///absolute/path/secrets.enc.yaml` for an absolute path. Percent-encode spaces and reserved URI characters in file paths.

With no fragment, the resource contains the decrypted file in its original format. Use `#/key/nested/0` to select a value from a YAML or JSON document. Use `~1` for a slash and `~0` for a tilde in a key. Strings are returned as plain text. Numbers, booleans, nulls, arrays, and objects are returned as JSON.

## Tests

Run `go test ./...` from the checkout. The integration test requires `pkl`, `sops`, and `age-keygen` on `PATH` and generates a temporary key and encrypted fixture. Run `go test -short ./...` to run only the unit tests.

## Releasing

Push a semantic-version tag such as `v0.1.0` to run the release workflow. After the tests pass, GoReleaser publishes the archives and checksums to GitHub Releases.

After publishing the GitHub release, the workflow updates the version, URLs, and SHA-256 checksums in the [Homebrew tap](https://github.com/pklhub/homebrew-pkl-reader-sops). The tap's `main` branch must contain `Formula/pkl-reader-sops.rb`. Set the `HOMEBREW_TAP_TOKEN` Actions secret in this repository to a fine-grained GitHub token with **Contents: Read and write** access to the tap. The token must be allowed to push to the tap's `main` branch.

# pkl-reader-sops

A Pkl external resource reader for local [SOPS](https://getsops.io/) files.

## Install

Requires Go 1.22.1 or later to build, Pkl 0.27 or later, and the SOPS CLI with the `decrypt` subcommand on `PATH`. Configure decryption keys for SOPS as you would for a direct CLI invocation.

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

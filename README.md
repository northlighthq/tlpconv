<h1 align="center">tlpconv</h1>

<p align="center">
  Convert Bitvise SSH Client profiles (<code>.tlp</code>) into OpenSSH <code>ssh_config</code> entries.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-lightgrey" alt="License" /></a>
  <img src="https://img.shields.io/badge/go-1.26+-5b8def" alt="Go 1.26+" />
</p>

## <img src=".github/icons/terminal.svg" width="20" height="20" alt="" /> Overview

Bitvise stores each profile in an undocumented binary `.tlp` file. tlpconv reads those files
and writes the equivalent `Host` blocks for `~/.ssh/config`, so the same connections work
from OpenSSH, Boreal or any other client that reads it.

- **Library first.** `ParseFile` returns a `Profile`, `Format` turns a list of them into
  `ssh_config` text.
- **No dependencies.** Only the Go standard library.
- **Strict.** A file it doesn't understand returns `ErrUnknownFormat` instead of guessing.

## <img src=".github/icons/grid.svg" width="20" height="20" alt="" /> What's converted

| Bitvise | ssh_config |
|---|---|
| Host, port, username | `HostName`, `Port`, `User` |
| Profile file name | `Host` alias |
| C2S port forwarding | `LocalForward` |
| S2C port forwarding | `RemoteForward` |
| SOCKS/HTTP proxy forwarding | `DynamicForward` |

Disabled forwarding rules are skipped. Passwords are never migrated, and keys kept in the
Bitvise key manager must be exported in OpenSSH format and added with `IdentityFile`.

## <img src=".github/icons/download.svg" width="20" height="20" alt="" /> Getting started

### Command line

```sh
go install github.com/northlighthq/tlpconv/cmd/tlpconv@latest

tlpconv work.tlp home.tlp >> ~/.ssh/config
```

### Library

```go
profile, err := tlpconv.ParseFile("work.tlp")

if err != nil {
	return err
}

fmt.Print(tlpconv.Format([]tlpconv.Profile{profile}))
```

### Development

```sh
go test ./...
go test -run=^$ -fuzz=FuzzParse -fuzztime=30s .
```

The profiles in `testdata/` were saved by Bitvise SSH Client 9.69 with made-up hosts and users.

## <img src=".github/icons/layers.svg" width="20" height="20" alt="" /> Project structure

```
tlpconv/
├── cmd/tlpconv/     # command line
├── profile.go       # Profile and Tunnel
├── reader.go        # length-prefixed binary reader
├── tlp.go           # .tlp parser
├── sshconfig.go     # ssh_config writer
└── testdata/        # sample profiles
```

## <img src=".github/icons/info.svg" width="20" height="20" alt="" /> Status

The `.tlp` format was worked out from files saved by Bitvise 9.69. Profiles from other
versions may fail with `ErrUnknownFormat`; please open an
[issue](https://github.com/northlighthq/tlpconv/issues) if yours does.

Not affiliated with Bitvise Limited. Released under the [MIT license](LICENSE).

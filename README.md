# gamename
A tiny commandline program written in Go to retrieve the name of a game given its AppID.

## Usage
```sh
$ gamename <appId>
```

Example:
```sh
$ gamename 440
Team Fortress 2
```

## Building and Installing
Requires `go` toolkit to be installed.

To build:
```sh
$ go build
```

To install, simply move `gamename` somewhere accessible on the path, like `/usr/local/bin`.

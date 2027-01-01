# rcp

Transfer one file per TCP connection. In an interactive terminal, buffered transfers show read and write speeds and buffer usage.

![Transfer dashboard](./screenshot.png)

Download a binary from the [releases page](https://github.com/masahide/rcp/releases), or build with Go 1.27.5 or later. From an extracted source archive, run `go build -buildvcs=false .`.

## Transfer a file

On the receiving machine:

```sh
rcp listen -l :1987 -o received.bin
```

On the sending machine, replace the example address with the receiver's address:

```sh
rcp send -d 192.0.2.1:1987 -i source.bin
```

The receiver exits after one connection. Transfers use raw TCP without authentication or encryption, so use rcp on a trusted network.

## Measure throughput

Discard the received data and send 100 MiB of generated zero bytes:

```sh
rcp listen -l :1987 --dummyOutput
rcp send -d 192.0.2.1:1987 --dummyInput 100MB
```

`--dummyInput` accepts positive byte counts and binary suffixes K, M, G, T, and P, with an optional B. Use `--bufSize` and `--maxBufNum` to control buffering, or `-s` (`--singlThread`) to copy without parallel buffering. Run `rcp send --help` or `rcp listen --help` for all options.

## Configuration

Use `--config path.yaml` or put settings in `$HOME/.rcp.yaml`. Use the long flag names as keys, for example:

```yaml
bufSize: 1048576
maxBufNum: 8
```

Command-line flags take precedence over `RCP_` environment variables (such as `RCP_BUFSIZE`), which take precedence over the configuration file.

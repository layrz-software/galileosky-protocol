# Example server

TCP server that acknowledges Galileosky devices and prints every value with its type.

```bash
go run . -port 5599
```

| Flag | Default | Meaning |
|---|---|---|
| `-host` | all interfaces | Address to listen on |
| `-port` | `5599` | TCP port |
| `-capture` | `capture.log` | File where each frame is saved before it is acknowledged |
| `-idle` | `15m` | Close a connection after this long without data |

To receive a real device, publish the port and point the device at the address that ngrok prints:

```bash
ngrok tcp 5599
```

The device does not send an acknowledged record again. On a device in production, add this server as the secondary one
instead of replacing the main server. The capture has real IMEIs and positions, so git ignores it.

Compressed packets are saved and acknowledged but not decoded, so turn compression off in the device to see their
values.

Local check, which answers `028f29`:

```bash
xxd -r -p ../testdata/spec_head.hex | nc -w 1 localhost 5599 | xxd -p
```

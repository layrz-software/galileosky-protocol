# Galileosky protocol

Go package that decodes the Galileosky device protocol into typed values. It has no dependencies.

It covers the protocol and nothing else: user data is delivered as the device sends it, and each application decides
what it means.

## Requirements

Go 1.27 or higher.

## Usage

```go
framer := galileosky.NewFramer(galileosky.DefaultMaxFrame)
sc := bufio.NewScanner(conn)
sc.Buffer(make([]byte, 0, 4096), galileosky.DefaultMaxFrame)
sc.Split(framer.SplitFunc())

for sc.Scan() {
	packet, err := galileosky.Decode(sc.Bytes())
	if err != nil {
		return err // close without an ACK: the device sends it again
	}
	store(packet) // before the ACK: the device does not send it again
	ack, err := galileosky.Ack(sc.Bytes())
	if err != nil {
		return err
	}
	if _, err := conn.Write(ack); err != nil {
		return err
	}
}
return sc.Err()
```

Every value has its own type:

```go
for _, record := range packet.Records {
	for _, tag := range record.Tags {
		switch v := tag.Value.(type) {
		case galileosky.Position: // v.Lat, v.Lon, v.Valid()
		case galileosky.Voltage:  // tag.Name() is "supply_voltage" or "battery_voltage"
		case galileosky.UserData: // raw bytes
		}
	}
}
```

`Record` has shortcuts for the common ones: `Time`, `Position`, `HDOP`, `UserData` and `Tag(id)`.

[`example/`](example) is a server you can run.

### API overview

| File | Content |
|---|---|
| `frame.go` | `Framer`: stream to frames, length and CRC |
| `packet.go` | `Packet`, `Record`, `Tag`, `Command` |
| `value.go` | `Value` and its types |
| `tags.go` | Table of tags: id, size, name and type |
| `decode.go` | `Decode` |
| `encode.go` | `Ack` and `Command.Encode` |
| `errors.go` | Errors |

### IMEI

Devices usually send the IMEI only in the first packet of a connection. Keep `Packet.IMEI` for the packets that follow.

### What is not interpreted

A frame with a valid CRC never fails because of a tag, so it can always be acknowledged.

- Tags with a known size but no decoding are `Unknown`: refrigeration units (`0x5B`), PressurePro (`0x5C`), the
  dosimeter (`0x5D`), and the self-test and collector archive extended tags.
- SPN (J1939) extended tags are `Unknown` together with the rest of their block, because the frame does not say how
  long they are.
- From an unknown main tag on, the bytes are in `Packet.Unparsed`.
- Compressed packets (`0x08`) return `ErrUnsupported`. Encrypted packets are not supported.

### Error handling

Every error about received bytes matches `ErrBadData`. Use `errors.Is` with the specific ones, such as `ErrBadCRC`.

## Documentation

- [How to test the communication](docs/communication-test.md)
- [Test report](docs/test-report.md)
- [Galileosky protocol manual](https://base.galileosky.com/articles/en-documentation/galileosky-protocol)

## License

MIT. See [LICENSE](LICENSE).

Copyright © 2026 Layrz, Inc.

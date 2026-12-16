# How to test the communication

This guide checks that frames reach a server and are decoded with this library. Start with level 1: it needs no device.

| Level | What it checks | What you need |
|---|---|---|
| 1. Sample frame | The server decodes and answers | Go 1.27 |
| 2. Device over BLE | Real frames are decoded correctly | A device and an app that forwards its frames |
| 3. Device over TCP | The device accepts the ACK and keeps sending | A device and ngrok |

## Start the server

```bash
git clone https://github.com/layrz-software/galileosky-protocol.git
cd galileosky-protocol/example
go run . -host 127.0.0.1 -port 5599
```

Leave it running and use another terminal for the next steps. With `-host 127.0.0.1` only your computer can connect.
Press Ctrl-C to stop it.

## Level 1: send a sample frame

From the root of the repository:

```bash
(xxd -r -p testdata/made_up_record.hex; sleep 1) | nc 127.0.0.1 5599 | xxd -p
```

- This terminal shows the ACK: `02de93`.
- The server prints the record. Check these values:

```
supply_voltage             Voltage        = 12.785 V
inputs                     Bits           = 5 (0b101)
user_data                  UserData       = 7F110102
```

## Level 2: a device over BLE

The device sends its frames over BLE to an app, and the app sends them over TCP to the server:

```
Galileosky --BLE--> app --TCP--> server
```

The app must send the original bytes of each complete frame, without changing them. Layrz developers can use the debug
build of `meu_smartank`, which already does it; its README has the steps.

1. Start the server, then connect the app to the device.
2. Check that the server prints a packet for each frame.
3. Switch an input of the device and look for the change in `inputs`. Each bit is one input:

| `inputs` | Input 0 | Input 1 |
|---|---|---|
| `0` (`0b0`) | off | off |
| `1` (`0b1`) | on | off |
| `2` (`0b10`) | off | on |
| `3` (`0b11`) | on | on |

If `inputs` does not change, compare `user_data` before and after: the script of the device may send the inputs there.

This level does not test the ACK, because the app receives it instead of the device.

## Level 3: a device over TCP

ngrok gives the server a public address. Anyone who has it can connect, so stop ngrok when you finish.

1. Start the server.
2. Run `ngrok tcp 5599`. It prints an address such as `tcp://0.tcp.ngrok.io:12345`.
3. Set that host and port in the device. Turn compression off, because compressed packets are not supported.
4. Check that the server prints packets and that the device keeps sending new ones.

On a device in production, add this server as the **secondary** one. The device does not send an acknowledged record
again, so replacing the main server would lose data.

## Problems

| What you see | Cause |
|---|---|
| `connected` but no packets | The device has not sent a complete frame yet |
| `CRC mismatch` | The frame was damaged or changed on the way |
| `unknown packet header` | The bytes are not a Galileosky frame, or some were lost |
| `unsupported packet type` | Compression is on in the device |
| `address already in use` | Another server is using the port; stop it or change `-port` |
| A date in 1970 | The device has not set its clock yet |

## Private data

The server saves every frame in `example/capture.log`, which contains IMEIs and positions. Git ignores it. Do not share
it or add it to the repository.

See the [test report](test-report.md) for the results obtained so far.

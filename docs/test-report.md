# Test report

Date: 2026-12-16

## Summary

The library decoded all the real traffic we gave it, without errors. Its output matches Layrz's Dart decoder in every
compared field, and it read the inputs of a real Galileosky device correctly as they were switched by hand.

One test is still pending: a device connected directly to a server over TCP.

| Check | Result |
|---|---|
| Frames decoded by both the Go and Dart decoders | 1,015 of 1,015 identical |
| Live frames from a real device | 144, no errors |
| Inputs switched by hand | 4 of 4 changes read correctly |
| Test coverage | 100% of statements (the organization requires 90%) |
| Linter | 0 issues |

Coverage says that the tests run every statement. It does not prove that there are no errors; the comparisons below are
the evidence that the values are right.

## Live test with a real device

The test used two transports: Bluetooth Low Energy (BLE) to read the frames from the device, and TCP to send them to the
service.

```
Galileosky --BLE--> Layrz app --TCP--> service (example server + this library)
```

1. **BLE:** a Layrz app running on a Mac connected to the device and received its frames as BLE notifications.
2. **TCP:** the app joined the fragments of each frame and sent the original bytes, without interpreting them, to the
   example server of this repository. Both ran on the same Mac.
3. **Decoding:** the server decoded each frame with this library and answered with the ACK.

The ACK reached the app, not the device, because the app does not send it back over BLE. That is why a direct TCP
connection from the device is still pending.

Frames arrived about every 3 seconds. Two inputs were switched on and then off:

| Time | Action | `inputs` | Input 0 | Input 1 |
|---|---|---|---|---|
| Start | None | `0` (`0b00`) | off | off |
| 15:19:00 | Input 0 on | `1` (`0b01`) | **on** | off |
| 15:19:12 | Input 1 on | `3` (`0b11`) | on | **on** |
| 15:20:16 | Input 0 off | `2` (`0b10`) | **off** | on |
| 15:20:44 | Input 1 off | `0` (`0b00`) | off | **off** |

- On this device the inputs travel in the standard inputs tag (`0x46`), not in the user data. Another device may be
  configured differently.
- Output 2 went off for one frame at 15:19:28 and again at 15:19:46. The cause in the device is not known.
- The device had no GPS fix, so this test does not cover real positions.

## Comparison with the Dart decoder

The same frames went through both decoders, and their output was compared line by line.

| Source | Frames | Records | Differences |
|---|---|---|---|
| One day of production traffic | 871 | 857 | 0 |
| Live test | 144 | 144 | 0 |
| **Total** | **1,015** | **1,001** | **0** |

Compared fields: IMEI, device number, unsent data flag, the main tags present in each record and their order, record
number, time, inputs, outputs, supply voltage, battery voltage, 29 CAN registers and the raw user data.

Not compared: position, speed, altitude, temperature, iButton and the extended tags.

## Other tests

| Test | What it proves |
|---|---|
| Comparison with flespi | 33 fields of one real message match |
| Manual examples | The head and command examples decode to the expected values |
| Frame cut at every position | It is always rejected with an error |
| Body cut by the device, with a valid CRC | What could be read is kept, and the rest is returned in `Unparsed` |
| Damaged frame | It is rejected because of its CRC |
| Fragmented or joined frames | The framer separates them correctly |
| Server replay of one day of traffic | 871 frames received and 871 acknowledged |
| Fuzzing | Over 1 million random inputs without a crash |

Tests that need real traffic are skipped on GitHub, because those files are private. Coverage is 100% there too.

## What the protocol covers

**Packets:** head, telemetry with one or more records, commands and their replies, and the acknowledgement (ACK).

| Group | Data |
|---|---|
| Device | IMEI, device number, hardware and firmware versions, status, temperature |
| Record | Number, time and milliseconds |
| Location | Position, speed, course, altitude, precision, satellites by system |
| Power | Supply and battery voltage |
| Inputs and outputs | Digital inputs and outputs, analog inputs |
| Motion | Acceleration and eco-driving |
| Sensors | Fuel, temperature, humidity, tires, RS232, Modbus and Bluetooth |
| Identification | iButton |
| CAN bus | Fuel consumed, engine, mileage and generic registers |
| Network | Cell tower, signal, SIM, Wi-Fi and MAC addresses |
| User data | Delivered as raw bytes, the same way flespi does |

Not every group appeared in the real traffic. Tags that did not appear are implemented from the manual.

## What it does not cover

- Compressed packets return `ErrUnsupported`. Encrypted packets are not supported.
- Refrigeration units, PressurePro, dosimeter, self-test and collector archive are delivered as raw bytes.
- J1939 (SPN) extended tags are delivered as raw bytes, together with the rest of their block.
- The user data is not interpreted, because the script loaded in each device decides its meaning.
- Commands longer than 255 bytes cannot be encoded.

## Pending

1. Connect a device directly over TCP, to confirm that it accepts the ACK and keeps sending.
2. Test with a GPS fix, to check real positions.

# Test report

Date: 2026-12-16

## Summary

The library decoded all the real traffic we gave it, without errors. Its output matches Layrz's Dart decoder in every
compared field, and it read the inputs of a real Galileosky device correctly as they were switched by hand.

The server side of TCP is tested. Still pending: a device that connects to the server by itself and receives our ACK.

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

## Frames to try

Use these frames to check the library yourself. Start the server as explained in
[How to test the communication](communication-test.md), then set `FRAME` to one of them and send it:

```bash
FRAME=<hexadecimal>
(echo "$FRAME" | xxd -r -p; sleep 1) | nc 127.0.0.1 5599 | xxd -p
```

The command prints the ACK, and the server prints the values. `TestDecodeReportFrames` checks these frames too.

### Sample frame

This is the frame that was compared with flespi. Its position was replaced and the CRC was calculated again, so its ACK
is not the `0202C4` of the original.

```
019F001073092064BC216B300FB29E43FFD39519FC3300000000346501350641F131423F0F432B450F004600009000000000C546D300000000D62626DB3FE8CD00DCB58C1400DD00000000DEFFFFFF7FE200000000E300000000E400000000E500000000E600000000E700000000E800000000E900000000EA227F647B1E000010DEC00000000000FB4E216BABE2CD00E14F216B3FE8CD0011000130FE0300850098A53B
```

ACK: `02a53b`. Result:

```
packet kind=telemetry imei="" unsent=false records=1
  record 1 time=2026-12-15 22:17:08.000 UTC
    archive_record_number      Uint           = 2419
    time                       Timestamp      = 2026-12-15 22:17:08 UTC
    position                   Position       = lat=-12.345678 lon=-65.432109 satellites=15 valid=true
    motion                     Motion         = speed=0.0 km/h course=0.0
    altitude                   Altitude       = 357
    accuracy                   Accuracy       = 6
    supply_voltage             Voltage        = 12.785 V
    battery_voltage            Voltage        = 3.903 V
    device_temperature         Temperature    = 43 C
    outputs                    Bits           = 15 (0b1111)
    inputs                     Bits           = 0 (0b0)
    ibutton_1                  IButton        = 0
    can8bitr1                  Register       = 70
    ibutton_2                  IButton        = 0
    can16bitr0                 Register       = 9766
    can32bitr0                 Register       = 13494335
    can32bitr1                 Register       = 1346741
    can32bitr2                 Register       = 0
    can32bitr3                 Register       = 2147483647
    user_0                     Uint           = 0
    user_1                     Uint           = 0
    user_2                     Uint           = 0
    user_3                     Uint           = 0
    user_4                     Uint           = 0
    user_5                     Uint           = 0
    user_6                     Uint           = 0
    user_7                     Uint           = 0
    user_data                  UserData       = 7F647B1E000010DEC00000000000FB4E216BABE2CD00E14F216B3FE8CD0011000130
    rssi                       RSSI           = -104 dBm
```

### Frames of the live test

These are the frames where each input changed. The IMEI was replaced with zeros and the CRC was calculated again; the
rest is what the device sent.

**Input 0 on** — ACK `02e40f`, `inputs = 1 (0b1)`

```
01800001A00231033030303030303030303030303030300432001000002043B30600301000000000000000003300000000340000350041C82D42F80D432E450F004601009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008FE40F
```

**Input 1 on** — ACK `022660`, `inputs = 3 (0b11)`

```
01800001A0023103303030303030303030303030303030043200100000204FB30600301000000000000000003300000000340000350041F52C42F80D432E450F004603009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F2660
```

**Input 0 off** — ACK `026270`, `inputs = 2 (0b10)`

```
01800001A0023103303030303030303030303030303030043200100000208FB30600301000000000000000003300000000340000350041332B42F90D432D450F004602009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F6270
```

**Input 1 off** — ACK `0271c6`, `inputs = 0 (0b0)`

```
01800001A002310330303030303030303030303030303004320010000020ABB306003010000000000000000033000000003400003500418C2D42F90D432E450F004600009000000000C400DB00000000DC00000000DD00000000DE00000000EA1C7F60103001004403D900000000000000000000000000000000000010FE030085008F71C6
```

Full result of the first one. In the other three, `inputs`, the time, the voltages and the temperature may change:

```
packet kind=telemetry imei="000000000000000" unsent=false records=1
    hardware_version           Uint           = 160
    firmware_version           Uint           = 49
    imei                       Text           = "000000000000000"
    device_number              Uint           = 50
  record 1 time=1970-01-06 01:58:27.000 UTC
    archive_record_number      Uint           = 0
    time                       Timestamp      = 1970-01-06 01:58:27 UTC
    position                   Position       = lat=0.000000 lon=0.000000 satellites=0 valid=false
    motion                     Motion         = speed=0.0 km/h course=0.0
    altitude                   Altitude       = 0
    accuracy                   Accuracy       = 0
    supply_voltage             Voltage        = 11.720 V
    battery_voltage            Voltage        = 3.576 V
    device_temperature         Temperature    = 46 C
    outputs                    Bits           = 15 (0b1111)
    inputs                     Bits           = 1 (0b1)
    ibutton_1                  IButton        = 0
    can8bitr0                  Register       = 0
    can32bitr0                 Register       = 0
    can32bitr1                 Register       = 0
    can32bitr2                 Register       = 0
    can32bitr3                 Register       = 0
    user_data                  UserData       = 7F60103001004403D900000000000000000000000000000000000010
    rssi                       RSSI           = -113 dBm
```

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
| ACK comparison with flespi | For that message, the library builds the same ACK that flespi sent: `0202C4` |
| Manual examples | The head and command examples decode to the expected values |
| Frame cut at every position | It is always rejected with an error |
| Body cut by the device, with a valid CRC | What could be read is kept, and the rest is returned in `Unparsed` |
| Damaged frame | It is rejected because of its CRC |
| Fragmented or joined frames | The framer separates them correctly |
| Server replay of one day of traffic | 871 frames received and 871 acknowledged |
| TCP over the internet | A sample frame sent through ngrok was decoded and acknowledged |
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

1. Connect a device directly over TCP, to confirm that it accepts the ACK and keeps sending. The device used here had no
   SIM card. Do it with the first device of the real service, adding the service as its secondary server.
2. Test with a GPS fix, to check real positions.

# Test data

Each `.hex` file holds one whole frame, CRC included.

- `spec_head`, `spec_command`, `spec_compressed`: examples of the Galileosky manual.
- `made_up_record`: a telemetry frame with invented values.

Git ignores `sample_*`, which holds traffic of real devices. The tests that need it are skipped when it is missing:

- `sample_record.hex` and `sample_record.flespi.json`: a frame and what flespi decoded from it.
- `sample_day.json`: one day of traffic of a device.

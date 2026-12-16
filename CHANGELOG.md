# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `Framer` to cut a TCP stream into frames.
- `Decode` to turn a frame into typed values, keeping what it cannot read.
- `Ack` and `Command.Encode` for what a server sends.
- Example TCP server.

package galileosky

type protoError string

// Error returns the message with the package name.
func (e protoError) Error() string { return "galileosky: " + string(e) }

// Is makes every error about received bytes match ErrBadData.
func (e protoError) Is(target error) bool {
	return target == ErrBadData && e != ErrInvalidCommand
}

var (
	// ErrBadData matches any error caused by the bytes received.
	ErrBadData error = protoError("bad data")
	// ErrTruncated means the data ends before the frame does.
	ErrTruncated error = protoError("truncated data")
	// ErrBadHeader means the first byte starts no known packet.
	ErrBadHeader error = protoError("unknown packet header")
	// ErrBadLength means the length field is not the size of the frame.
	ErrBadLength error = protoError("invalid frame length")
	// ErrFrameTooLarge means the frame exceeds the Framer's maximum.
	ErrFrameTooLarge error = protoError("frame too large")
	// ErrBadCRC means the frame arrived damaged.
	ErrBadCRC error = protoError("CRC mismatch")
	// ErrUnsupported means the frame is valid but this package cannot decode it, such as a compressed packet.
	ErrUnsupported error = protoError("unsupported packet type")
	// ErrInvalidCommand means a Command cannot be encoded.
	ErrInvalidCommand error = protoError("invalid command")
)

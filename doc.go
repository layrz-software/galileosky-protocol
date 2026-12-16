// Package galileosky decodes the Galileosky device protocol.
//
// A [Framer] cuts a TCP stream into frames, [Decode] turns each frame into a [Packet] of typed
// values, and [Ack] builds the answer the device waits for. Without that answer the device sends
// the frame again. [Command.Encode] builds the frames that a server sends.
//
// A value keeps the units of the Galileosky manual. [UserData] is delivered as sent, because its
// meaning depends on the script loaded in each device.
//
// Every error about received bytes matches [ErrBadData].
//
// Protocol: https://base.galileosky.com/articles/en-documentation/galileosky-protocol
package galileosky

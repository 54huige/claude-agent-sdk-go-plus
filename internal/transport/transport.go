// Package transport provides transport implementations for Claude SDK.
package transport

import "context"

// Transport is the interface for Claude communication transports.
//
// This is a low-level transport interface that handles raw I/O with the Claude
// process or service. The Query class builds on top of this to implement the
// control protocol and message routing.
type Transport interface {
	// Connect establishes the transport connection.
	// For subprocess transports, this starts the process.
	// For network transports, this establishes the connection.
	Connect(ctx context.Context) error

	// Write sends raw data to the transport.
	// data is typically JSON + newline.
	Write(data string) error

	// ReadMessages returns a channel that receives parsed JSON messages.
	ReadMessages() <-chan map[string]interface{}

	// Close closes the transport connection and cleans up resources.
	Close() error

	// IsReady returns true if transport is ready to send/receive messages.
	IsReady() bool

	// EndInput ends the input stream (closes stdin for process transports).
	EndInput() error
}

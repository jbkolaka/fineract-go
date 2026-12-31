package jms

// MessageFactory creates JMS messages.
//
// In Java this returns a jakarta.jms.BytesMessage (the JMS bytes message). Go
// has no JMS — the Go equivalent depends on your messaging library:
//   - a message struct carrying the payload (e.g. []byte), or
//   - the library's own message type (e.g. ActiveMQ's Go client, STOMP, or a
//     generic message envelope with headers/body).
//
// The Go interface is the structural counterpart: create a byte message from
// the payload bytes.
type MessageFactory interface {
	CreateByteMessage(msg []byte) (ByteMessage, error)
}

// ByteMessage is the Go placeholder for the JMS BytesMessage — a message
// carrying raw bytes. In a real Go port this would be your messaging library's
// message type or a simple struct.
type ByteMessage struct {
	Body []byte
}

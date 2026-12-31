package jms

// ActiveMQMessageFactory is the ActiveMQ implementation of MessageFactory.
//
// In Java this creates an org.apache.activemq.command.ActiveMQBytesMessage (the
// ActiveMQ JMS bytes message) and writes the bytes to it. Go has no JMS —
// ActiveMQ supports multiple protocols; the Go client options:
//   - github.com/go-stomp/stomp (STOMP protocol — create a message with the
//     payload)
//   - the ActiveMQ Artemis Go client, or the AMQP 1.0 client
//   - a generic message envelope if you're using a message abstraction
//
// The Go version builds the message with the payload bytes.
type ActiveMQMessageFactory struct{}

func NewActiveMQMessageFactory() *ActiveMQMessageFactory {
	return &ActiveMQMessageFactory{}
}

func (f *ActiveMQMessageFactory) CreateByteMessage(msg []byte) (ByteMessage, error) {
	// The Java: ActiveMQBytesMessage result = new ActiveMQBytesMessage();
	// result.writeBytes(msg); return result;
	// The Go: construct the message with the payload bytes (the copy avoids
	// aliasing the caller's slice).
	return ByteMessage{Body: append([]byte(nil), msg...)}, nil
}

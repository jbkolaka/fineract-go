package core

// Command is the generic command envelope used by the command dispatcher.
type Command[P any] struct {
	payload P
}

func (c *Command[P]) SetPayload(payload P) {
	c.payload = payload
}

func (c *Command[P]) Payload() P {
	return c.payload
}

// CommandHandler handles a command of payload type P and produces a result R.
type CommandHandler[P any, R any] interface {
	Handle(command *Command[P]) (R, error)
}

// CommandDispatcher dispatches commands to their registered handlers.
type CommandDispatcher struct {
	handlers map[any]func(any) (any, error)
}

func NewCommandDispatcher() *CommandDispatcher {
	return &CommandDispatcher{handlers: make(map[any]func(any) (any, error))}
}

// Register associates a command key with a dispatch function.
func (d *CommandDispatcher) Register(key any, dispatch func(any) (any, error)) {
	if d.handlers == nil {
		d.handlers = make(map[any]func(any) (any, error))
	}
	d.handlers[key] = dispatch
}

// Dispatch runs the handler registered for the command. When no handler is
// registered the command is echoed back as its own result.
func (d *CommandDispatcher) Dispatch(command any) (any, error) {
	if d != nil && d.handlers != nil {
		if dispatch, ok := d.handlers[command]; ok {
			return dispatch(command)
		}
	}
	return command, nil
}

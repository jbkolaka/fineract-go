package serialization

// AbstractFromCommandJSONDeserializer is an abstract implementation of
// FromCommandJSONDeserializer that can be extended for specific commands.
//
// In Java this is an abstract class providing the default delegation for the
// three commandFromCommandJson overloads (the 1-arg delegates to the 2-arg with a
// nil resourceId; the 2-arg delegates to the 3-arg with makerCheckerApproval =
// false) — leaving the 3-arg as the abstract method concrete deserializers
// implement. Go has no abstract classes — this is a struct meant to be embedded
// by concrete deserializers, with the 3-arg method implemented by the concrete
// type (the Go interface has no abstract method bodies, so the concrete types
// implement all three methods, optionally delegating to a shared helper).
type AbstractFromCommandJSONDeserializer[T any] struct{}

// CommandFromCommandJSON delegates to the 3-arg form with a nil resource id.
func (d *AbstractFromCommandJSONDeserializer[T]) CommandFromCommandJSON(json string) T {
	return d.CommandFromCommandJSONWithApproval(nil, json, false)
}

// CommandFromCommandJSONWithResourceID delegates to the 3-arg form with
// makerCheckerApproval = false.
func (d *AbstractFromCommandJSONDeserializer[T]) CommandFromCommandJSONWithResourceID(resourceID *int64, json string) T {
	return d.CommandFromCommandJSONWithApproval(resourceID, json, false)
}

// CommandFromCommandJSONWithApproval is the 3-arg form (stub).
func (d *AbstractFromCommandJSONDeserializer[T]) CommandFromCommandJSONWithApproval(resourceID *int64, json string, makerCheckerApproval bool) T {
	var zero T
	return zero
}

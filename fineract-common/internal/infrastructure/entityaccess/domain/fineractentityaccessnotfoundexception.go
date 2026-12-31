package domain

type FineractEntityAccessNotFoundException struct {
	Identifier string
}

func (e *FineractEntityAccessNotFoundException) Error() string {
	return "entity access not found: " + e.Identifier
}
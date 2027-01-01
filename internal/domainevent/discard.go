package domainevent

// Discard is an Emitter that drops each event: for code whose caller emits
// what happened itself.
type Discard struct{}

func (Discard) Emit(Event) {}

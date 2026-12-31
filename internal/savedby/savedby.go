// Package savedby says for the metrics whether the asking clone or another one
// saved a map or stored an answer (#2084). It names no clone.
package savedby

// Clone is whose a saved map or a stored answer is, as the asking clone sees
// it.
type Clone int

const (
	Unknown Clone = iota // saved without a clone
	Own
	Other
)

// Of is whose a thing is that the clone saved stored, for the clone asking.
func Of(saved, asking string) Clone {
	switch saved {
	case "":
		return Unknown
	case asking:
		return Own
	}
	return Other
}

// Joined is whose an answer is that is made of parts: another clone's if one
// part is, else not known if one part is not, or without a part.
func Joined(parts []Clone) Clone {
	joined := Unknown
	for i, c := range parts {
		if i == 0 || c == Other || c == Unknown && joined == Own {
			joined = c
		}
	}
	return joined
}

// Field is the field of a metrics line that names a map, none if it is not
// known whose the map is.
func (c Clone) Field() []any {
	switch c {
	case Own:
		return []any{"clone", "own"}
	case Other:
		return []any{"clone", "other"}
	}
	return nil
}

// Counted are the fields of a store hit: how many of its answers are the
// clone's own and how many are another's, none for a count of zero.
func Counted(hits ...Clone) []any {
	n := map[Clone]int{}
	for _, c := range hits {
		n[c]++
	}
	var fields []any
	if n[Own] > 0 {
		fields = append(fields, "own_clone", n[Own])
	}
	if n[Other] > 0 {
		fields = append(fields, "other_clone", n[Other])
	}
	return fields
}

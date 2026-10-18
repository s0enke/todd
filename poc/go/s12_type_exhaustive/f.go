package s12_type_exhaustive

type Light int

const (
	Red Light = iota
	Green
)

func Next(l Light) Light {
	if l == Red {
		return Green
	}
	return Red
}

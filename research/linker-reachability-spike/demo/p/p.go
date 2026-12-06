package p

import "reflect"

type Planner interface{ Plan() int }

// Run calls Plan through a named interface.
func Run(x any) int {
	if p, ok := x.(Planner); ok {
		return p.Plan()
	}
	return 0
}

// HasHook asserts an anonymous interface and never calls its method.
func HasHook(x any) bool {
	_, ok := x.(interface{ Hook() })
	return ok
}

// Count reads the method set by reflection, by count only.
func Count(x any) int { return reflect.TypeOf(x).NumMethod() }

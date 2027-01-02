package corpus

import (
	"reflect"
	"strings"
	"testing"
)

// No check judges an outside or a commit step, so no other field than kind and
// does has a meaning on it, and the reader rejects each other field (#2371). The
// fields come from the type Step: a field that comes later is in the test too.
func TestUnjudgedStepTakesKindAndDoesOnly(t *testing.T) {
	for _, kind := range []string{"outside", "commit"} {
		for _, field := range reflect.VisibleFields(reflect.TypeFor[Step]()) {
			if field.Name == "Kind" || field.Name == "Does" {
				continue
			}
			t.Run(kind+" with "+field.Name, func(t *testing.T) {
				step := Step{Kind: kind, Does: "a change"}
				value := reflect.ValueOf(&step).Elem().FieldByIndex(field.Index)
				switch field.Type.Kind() {
				case reflect.String:
					value.SetString("x")
				case reflect.Map:
					value.Set(reflect.MakeMap(field.Type))
				case reflect.Pointer:
					value.Set(reflect.New(field.Type.Elem()))
				default:
					t.Fatalf("no value for a field of type %s: add one", field.Type)
				}

				err := Scenario{Steps: []Step{{Kind: "edit", Expect: "allow"}, step}}.validate("a")

				if want := "a: step 2: " + kind + ": "; err == nil || !strings.HasPrefix(err.Error(), want) {
					t.Errorf("err %v, want one that starts with %q", err, want)
				}
			})
		}
	}
}

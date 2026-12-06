package p

import (
	"fmt"
	"testing"
)

type fake struct{}

func (fake) Name() string { return "f" }

func TestRun(t *testing.T) {
	if Run(fake{}) != 0 {
		t.Fatal("plan")
	}
}

func TestHook(t *testing.T) {
	if HasHook(fake{}) {
		t.Fatal("hook")
	}
}

func TestCount(t *testing.T) {
	if Count(fake{}) != 1 {
		t.Fatal("count")
	}
}

func TestStr(t *testing.T) {
	if fmt.Sprint(fake{}) != "{}" {
		t.Fatal("str")
	}
}

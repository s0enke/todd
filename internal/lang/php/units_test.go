package php

import (
	"archive/tar"
	"bytes"
	"cmp"
	"testing"
	"time"
)

// A test method's time is the sum of its data sets' (#477): it is one unit,
// and UnitsLimit sizes its run by it.
func TestUnitTimeSumsDataSets(t *testing.T) {
	junit := `<testsuites><testsuite>` +
		`<testcase name="testAdds with data set #0" class="Tests\Unit\CalcTest" time="0.25"/>` +
		`<testcase name="testAdds with data set #1" class="Tests\Unit\CalcTest" time="0.5"/>` +
		`</testsuite></testsuites>`
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	err := w.WriteHeader(&tar.Header{Name: "junit.xml", Mode: 0o644, Size: int64(len(junit))})
	if err == nil {
		_, err = w.Write([]byte(junit))
	}
	if err = cmp.Or(err, w.Close()); err != nil {
		t.Fatal(err)
	}

	m, err := PHP{}.ParseUnits(b.Bytes())

	if err != nil || len(m.Units) != 1 || m.Units[0].Elapsed != 750*time.Millisecond {
		t.Errorf("got %+v, %v; want one unit of 750ms", m.Units, err)
	}
}

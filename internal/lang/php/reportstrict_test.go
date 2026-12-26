package php

import "testing"

// ParseSurvivors reads the mutation run's stdout strictly (#1810): one
// object with the root and Infection's log. Anything else is a problem,
// never a report without survivors.
func TestParseSurvivorsOfABrokenReport(t *testing.T) {
	if got, err := (PHP{}).ParseSurvivors([]byte("{\"root\": \"/w\", \"log\": {}}\n")); err != nil || len(got) != 0 {
		t.Errorf("a log with no mutant: %+v, %v; want none and no error", got, err)
	}
	for _, stdout := range []string{
		"",
		"\n",
		"null\n",
		"{}\n",
		"{\"root\": \"/w\", \"log\": }\n",
		"{\"root\": \"/w\", \"log\": null}\n",
		"{\"root\": \"/w\"}\n",
		"{\"log\": {}}\n",
		"{\"root\": \"/w\", \"log\": {",
		"noise\n{\"root\": \"/w\", \"log\": {}}\n",
		"{\"root\": \"/w\", \"log\": {}}\nnoise\n",
	} {
		if got, err := (PHP{}).ParseSurvivors([]byte(stdout)); err == nil {
			t.Errorf("%q: got %+v, want an error", stdout, got)
		}
	}
}

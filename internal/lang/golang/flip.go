package golang

import "encoding/json"

// ParseFlips reads the interface-flip analysis's JSON (type name -> verdict)
// and returns the types it proved gain no interface (#1054). A type marked
// flip or unknown is left out, so the caller treats it as a flip; broken
// output is an error, and the caller then treats every type as a flip
// (unknown counts as a flip, the fail-safe).
func (Go) ParseFlips(stdout []byte) (map[string]bool, error) {
	var verdicts map[string]string
	if err := json.Unmarshal(stdout, &verdicts); err != nil {
		return nil, err
	}
	noFlip := map[string]bool{}
	for name, verdict := range verdicts {
		if verdict == "noflip" {
			noFlip[name] = true
		}
	}
	return noFlip, nil
}

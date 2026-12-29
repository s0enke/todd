package php

// PackagesOf names no package: PHP can load any file at run time, so its
// tests can run each of files, and the listing does not tell the package
// (#2201).
func (PHP) PackagesOf(_ []byte, files []string) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range files {
		out[f] = ""
	}
	return out, nil
}

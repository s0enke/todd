// Command failedtests prints, of a go test -json stream on stdin, the
// output of each failed test and of each package that failed outside any
// test (#937): CI keeps the stream, its log shows only what failed.
package main

import (
	"io"
)

func main() {}

func failed(io.Reader, io.Writer) error {
	return nil
}

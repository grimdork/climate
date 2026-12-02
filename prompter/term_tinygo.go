//go:build tinygo

package prompter

import (
	"io"
	"os"
)

func readPassword() ([]byte, error) {
	// TinyGo does not support terminal echo suppression.
	// Read a line from stdin without hiding input.
	var buf []byte
	tmp := make([]byte, 4096)
	for {
		n, err := os.Stdin.Read(tmp[:])
		if n > 0 {
			buf = append(buf, tmp[:n]...)
			if tmp[n-1] == '\n' {
				break
			}
		}
		if err != nil {
			if err == io.EOF && len(buf) > 0 {
				break
			}
			return nil, err
		}
	}
	if len(buf) > 0 && buf[len(buf)-1] == '\n' {
		buf = buf[:len(buf)-1]
	}
	if len(buf) > 0 && buf[len(buf)-1] == '\r' {
		buf = buf[:len(buf)-1]
	}
	return buf, nil
}

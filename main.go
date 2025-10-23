package main

import (
	"compress/gzip"
	"crypto/sha1"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
)

func main() {

}

// SHA1Sig returns shasum of uncompressed gzip.
func SHA1Sig(fileName string) (string,  error)  {
	file, err := os.Open(fileName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	r, err := gzip.NewReader(file)
	if err != nil {
		return "", fmt.Errorf("%q - gzip: %w", fileName, err)
	}
	defer r.Close()

	w := sha1.New()
	if _, err := io.Copy()
}

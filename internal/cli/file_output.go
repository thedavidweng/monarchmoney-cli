package cli

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func validateCompression(value string) error {
	switch value {
	case "", "none", "gzip":
		return nil
	default:
		return fmt.Errorf("unsupported compression %q: expected none or gzip", value)
	}
}

func gzipOutputPath(path string) string {
	if strings.HasSuffix(path, ".gz") {
		return path
	}
	return path + ".gz"
}

func writeOutputFileAtomically(path string, compress bool, write func(io.Writer) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	var out io.Writer
	var buffered *bufio.Writer
	var zipped *gzip.Writer
	if compress {
		zipped = gzip.NewWriter(tmp)
		buffered = bufio.NewWriter(zipped)
	} else {
		buffered = bufio.NewWriterSize(tmp, 64*1024)
	}
	out = buffered

	writeErr := write(out)
	if buffered != nil {
		if err := buffered.Flush(); err != nil && writeErr == nil {
			writeErr = err
		}
	}
	if zipped != nil {
		if err := zipped.Close(); err != nil && writeErr == nil {
			writeErr = err
		}
	}
	if err := tmp.Close(); err != nil && writeErr == nil {
		writeErr = err
	}
	if writeErr != nil {
		return writeErr
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	committed = true
	return nil
}

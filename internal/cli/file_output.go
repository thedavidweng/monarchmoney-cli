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

func resolveOutputSymlinks(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, nil
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", fmt.Errorf("failed to resolve output symlink: %w", err)
		}
		path = resolved
	}
	info, err = os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, nil
		}
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("output path %q is not a regular file", path)
	}
	return path, nil
}

func writeOutputFileAtomically(path string, compress bool, write func(io.Writer) error) error {
	path, err := resolveOutputSymlinks(path)
	if err != nil {
		return err
	}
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

	out := io.Writer(tmp)
	var buffered *bufio.Writer
	var zipped *gzip.Writer
	if compress {
		zipped = gzip.NewWriter(tmp)
		buffered = bufio.NewWriter(zipped)
		out = buffered
	}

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

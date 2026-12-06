package cli

import (
	"bufio"
	"compress/gzip"
	"errors"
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
	resolved, err := resolveSymlinksAllowMissing(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		if os.IsNotExist(err) {
			return resolved, nil
		}
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("output path %q is not a regular file", resolved)
	}
	return resolved, nil
}

func resolveSymlinksAllowMissing(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("failed to resolve output symlink: %w", err)
	}
	if info, statErr := os.Lstat(path); statErr == nil && info.Mode()&os.ModeSymlink != 0 {
		target, readErr := os.Readlink(path)
		if readErr != nil {
			return "", readErr
		}
		if !filepath.IsAbs(target) {
			target = filepath.Dir(path) + string(os.PathSeparator) + target //nolint:gocritic // Join would clean ../ before resolving directory symlinks.
		}
		return resolveSymlinksAllowMissing(target)
	}
	return resolveMissingPath(path)
}

func resolveMissingPath(path string) (string, error) {
	parts := []string{filepath.Base(path)}
	parent := filepath.Dir(path)
	for {
		resolved, err := filepath.EvalSymlinks(parent)
		if err == nil {
			parts = append([]string{resolved}, parts...)
			return filepath.Join(parts...), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		base := filepath.Base(parent)
		if base == ".." {
			return "", err
		}
		next := filepath.Dir(parent)
		if next == parent {
			return "", err
		}
		parts = append([]string{base}, parts...)
		parent = next
	}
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

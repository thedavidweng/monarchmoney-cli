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

func dirPathNoClean(path string) string {
	volume := filepath.VolumeName(path)
	last := -1
	for i := len(path) - 1; i >= len(volume); i-- {
		if os.IsPathSeparator(path[i]) {
			last = i
			break
		}
	}
	if last < len(volume) {
		if volume != "" {
			return volume + "."
		}
		return "."
	}
	if last == len(volume) {
		return path[:last+1]
	}
	return path[:last]
}

func joinPathNoClean(dir, elem string) string {
	if dir == "" || os.IsPathSeparator(dir[len(dir)-1]) {
		return dir + elem
	}
	return dir + string(os.PathSeparator) + elem //nolint:gocritic // filepath.Join cleans ".." before the kernel can resolve symlinked parents
}

func resolveOutputSymlinks(path string) (string, error) {
	if path != "" && os.IsPathSeparator(path[len(path)-1]) {
		return "", fmt.Errorf("output path %q is a directory", path)
	}
	current := path
	for range 255 {
		info, err := os.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				return current, nil
			}
			return "", err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			if info.IsDir() {
				return "", fmt.Errorf("output path %q is a directory", path)
			}
			if !info.Mode().IsRegular() {
				return "", fmt.Errorf("output path %q is not a regular file", path)
			}
			return current, nil
		}

		target, err := os.Readlink(current)
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(target) {
			target = joinPathNoClean(dirPathNoClean(current), target)
		}
		current = target
	}
	return "", fmt.Errorf("too many levels of symbolic links resolving %q", path)
}

func writeOutputFileAtomically(path string, compress bool, write func(io.Writer) error) error {
	resolvedPath, err := resolveOutputSymlinks(path)
	if err != nil {
		return err
	}
	path = resolvedPath

	tmp, err := os.CreateTemp(dirPathNoClean(path), filepath.Base(path)+".tmp-*")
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

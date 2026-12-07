package cli

import (
	"bytes"
	"compress/gzip"
	stderrors "errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestGzipOutputPath(t *testing.T) {
	if got := gzipOutputPath("transactions.csv"); got != "transactions.csv.gz" {
		t.Fatalf("gzipOutputPath() = %q", got)
	}
	if got := gzipOutputPath("transactions.csv.gz"); got != "transactions.csv.gz" {
		t.Fatalf("gzipOutputPath() = %q", got)
	}
}

func TestWriteOutputFileAtomicallyGzipRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transactions.csv.gz")
	var source bytes.Buffer
	for i := 0; i < 2000; i++ {
		source.WriteString("2026-05-08,tx,account,Merchant,PLAID,,Category,Group,expense,-20.00,multilingual  notes,tag,,false,false,false,,false,\n")
	}

	if err := writeOutputFileAtomically(path, true, func(w io.Writer) error {
		_, err := io.Copy(w, bytes.NewReader(source.Bytes()))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}

	compressed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(compressed) >= len(source.Bytes()) {
		t.Fatalf("gzip size %d not smaller than repetitive source size %d", len(compressed), len(source.Bytes()))
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	roundtrip, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if err := zr.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(roundtrip, source.Bytes()) {
		t.Fatal("gzip roundtrip differs from source")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o, want 600", info.Mode().Perm())
	}
}

func TestWriteOutputFileAtomicallyFollowsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "transactions.csv")
	linkDir := filepath.Join(dir, "links")
	if err := os.Mkdir(linkDir, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(linkDir, "transactions-link.csv")
	if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../transactions.csv", link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new\n"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}

	resolved, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("output path is no longer a symlink: %v", err)
	}
	if resolved != "../transactions.csv" {
		t.Fatalf("symlink target = %q, want relative target to be preserved", resolved)
	}
	contents, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "new\n" {
		t.Fatalf("target contents = %q, want new CSV", contents)
	}
}

func TestWriteOutputFileAtomicallyRejectsDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := writeOutputFileAtomically(dir, false, func(w io.Writer) error { return nil }); err == nil {
		t.Fatal("directory output path was accepted")
	}
}

func TestWriteOutputFileAtomicallyRejectsSlashTerminatedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transactions.csv")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(path+string(os.PathSeparator), false, func(w io.Writer) error {
		_, err := w.Write([]byte("new\n"))
		return err
	}); err == nil {
		t.Fatal("slash-terminated file output path was accepted")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "old\n" {
		t.Fatalf("file was overwritten: %q", contents)
	}
}

func TestWriteOutputFileAtomicallyPreservesSymlinkParentTraversal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	realDir := filepath.Join(b, "realdir")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, filepath.Join(a, "dirlink")); err != nil {
		t.Fatal(err)
	}
	sep := string(os.PathSeparator)
	output := a + sep + "dirlink" + sep + ".." + sep + "file.csv"

	if err := writeOutputFileAtomically(output, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new\n"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}
	contents, err := os.ReadFile(filepath.Join(b, "file.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "new\n" {
		t.Fatalf("target contents = %q, want new CSV", contents)
	}
	if _, err := os.Lstat(filepath.Join(a, "file.csv")); !os.IsNotExist(err) {
		t.Fatalf("lexically cleaned output path exists or errored unexpectedly: %v", err)
	}
}

func TestWriteOutputFileAtomicallyPreservesSymlinkTargetParentTraversal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	root := t.TempDir()
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	realDir := filepath.Join(b, "realdir")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(a, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realDir, filepath.Join(a, "dirlink")); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(a, "transactions-link.csv")
	if err := os.Symlink("dirlink/../target.csv", link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new\n"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}
	contents, err := os.ReadFile(filepath.Join(b, "target.csv"))
	if err != nil {
		t.Fatal(err)
	}
	if string(contents) != "new\n" {
		t.Fatalf("target contents = %q, want new CSV", contents)
	}
	if _, err := os.Lstat(filepath.Join(a, "target.csv")); !os.IsNotExist(err) {
		t.Fatalf("lexically cleaned symlink target exists or errored unexpectedly: %v", err)
	}
}

func TestWriteOutputFileAtomicallyRejectsNamedPipe(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("mkfifo is unavailable on Windows")
	}
	dir := t.TempDir()
	fifo := filepath.Join(dir, "export.fifo")
	if err := exec.Command("mkfifo", fifo).Run(); err != nil {
		t.Fatalf("mkfifo() error = %v", err)
	}

	if err := writeOutputFileAtomically(fifo, false, func(w io.Writer) error { return nil }); err == nil {
		t.Fatal("named pipe output path was accepted")
	}
	info, err := os.Lstat(fifo)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeNamedPipe == 0 {
		t.Fatal("named pipe was replaced")
	}
}

func TestWriteOutputFileAtomicallyWriteFailureCleansUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.csv")
	want := stderrors.New("write failed")

	err := writeOutputFileAtomically(path, true, func(w io.Writer) error {
		if _, err := w.Write([]byte("partial")); err != nil {
			t.Fatalf("partial write error = %v", err)
		}
		return want
	})
	if !stderrors.Is(err, want) {
		t.Fatalf("writeOutputFileAtomically() error = %v, want %v", err, want)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("target exists after failed write: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.Contains(entry.Name(), ".tmp-") {
			t.Fatalf("temporary output remains: %s", entry.Name())
		}
	}
}

func TestValidateCompression(t *testing.T) {
	for _, value := range []string{"", "none", "gzip"} {
		if err := validateCompression(value); err != nil {
			t.Fatalf("validateCompression(%q) error = %v", value, err)
		}
	}
	if err := validateCompression("zip"); err == nil {
		t.Fatal("validateCompression(zip) error = nil")
	}
}

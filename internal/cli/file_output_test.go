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
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions = %o, want 600", info.Mode().Perm())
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

func TestWriteOutputFileAtomicallyPreservesOutputSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "target.csv")
	link := filepath.Join(dir, "linked.csv")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("output symlink was replaced by a regular file")
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" {
		t.Fatalf("symlink target content = %q, want new", content)
	}
}

func TestWriteOutputFileAtomicallyResolvesRelativeSymlinkThroughDirectoryLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	dir := t.TempDir()
	inner := filepath.Join(dir, "nested", "inner")
	if err := os.MkdirAll(inner, 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "nested", "target.csv")
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("nested", "inner"), filepath.Join(dir, "dirlink")); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked.csv")
	if err := os.Symlink("dirlink/../target.csv", link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" {
		t.Fatalf("resolved symlink target content = %q, want new", content)
	}
	if _, err := os.Lstat(filepath.Join(dir, "target.csv")); !os.IsNotExist(err) {
		t.Fatalf("lexically collapsed wrong-path file exists: %v", err)
	}
}

func TestWriteOutputFileAtomicallyCreatesDanglingSymlinkTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "created.csv")
	link := filepath.Join(dir, "linked.csv")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new"))
		return err
	}); err != nil {
		t.Fatalf("writeOutputFileAtomically() error = %v", err)
	}
	content, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "new" {
		t.Fatalf("dangling symlink target content = %q, want new", content)
	}
	info, err := os.Lstat(link)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("output symlink was replaced by a regular file")
	}
}

func TestWriteOutputFileAtomicallyRejectsSymlinkLoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires additional privileges on Windows")
	}
	dir := t.TempDir()
	a := filepath.Join(dir, "a.csv")
	b := filepath.Join(dir, "b.csv")
	if err := os.Symlink(b, a); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, b); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(a, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new"))
		return err
	}); err == nil {
		t.Fatal("writeOutputFileAtomically() error = nil, want symlink loop failure")
	}
	info, err := os.Lstat(a)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("symlink loop entry was replaced")
	}
}

func TestWriteOutputFileAtomicallyRejectsNamedPipeTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("named pipe test uses mkfifo")
	}
	dir := t.TempDir()
	fifo := filepath.Join(dir, "pipe.csv")
	if err := exec.Command("mkfifo", fifo).Run(); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked.csv")
	if err := os.Symlink(fifo, link); err != nil {
		t.Fatal(err)
	}

	if err := writeOutputFileAtomically(link, false, func(w io.Writer) error {
		_, err := w.Write([]byte("new"))
		return err
	}); err == nil {
		t.Fatal("writeOutputFileAtomically() error = nil, want named pipe failure")
	}
	info, err := os.Lstat(fifo)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeNamedPipe == 0 {
		t.Fatal("named pipe was replaced")
	}
}

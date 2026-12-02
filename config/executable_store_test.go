package config

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExecutableStoreRetainsIdentityAcrossSaves(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("store unsupported")
	}
	if os.Getenv("SERIALGO_EXECUTABLE_STORE_TEST") == "1" {
		testExecutableStoreRetainsIdentityAcrossSaves(t)
		return
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.Open(executable)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	dir := t.TempDir()
	copyPath := filepath.Join(dir, filepath.Base(executable))
	copyFile, err := os.OpenFile(copyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if err != nil {
		t.Fatal(err)
	}
	_, copyErr := io.Copy(copyFile, source)
	closeErr := copyFile.Close()
	if copyErr != nil {
		t.Fatal(copyErr)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
	cmd := exec.Command(copyPath, "-test.run=^TestExecutableStoreRetainsIdentityAcrossSaves$")
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), "SERIALGO_EXECUTABLE_STORE_TEST=1")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("executable store test: %v\n%s", err, output)
	}
	if _, err := os.Stat(filepath.Join(cmd.Dir, "config.toml")); !os.IsNotExist(err) {
		t.Fatalf("working directory configuration unexpectedly exists: %v", err)
	}
}

func testExecutableStoreRetainsIdentityAcrossSaves(t *testing.T) {
	store, err := OpenExecutableStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	settings, path, initial, err := store.LoadWithIdentity()
	if err != nil {
		t.Fatal(err)
	}
	defer initial.Close()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(filepath.Dir(executable), "config.toml") {
		t.Fatalf("configuration path = %q, executable = %q", path, executable)
	}

	var previous *os.File
	defer func() {
		if previous != nil {
			previous.Close()
		}
	}()
	for _, text := range []string{"first save", "second save"} {
		settings.SendText = text
		saved, err := store.SaveWithIdentity(path, settings)
		if err != nil {
			t.Fatal(err)
		}
		if previous != nil {
			previous.Close()
		}
		previous = saved
		_, current, name, err := store.OutputIdentity()
		if err != nil {
			t.Fatal(err)
		}
		info, err := saved.Stat()
		if err != nil {
			t.Fatal(err)
		}
		if name != "config.toml" || current == nil || !os.SameFile(info, current) {
			t.Fatalf("saved identity does not match current configuration: name=%q", name)
		}
		got := defaults()
		if err := decode(path, &got); err != nil || got.SendText != text {
			t.Fatalf("saved text = %q, want %q: %v", got.SendText, text, err)
		}
	}

	external := []byte("SendText = \"external\"\n")
	if err := os.WriteFile(path, external, 0600); err != nil {
		t.Fatal(err)
	}
	settings.SendText = "stale"
	saved, err := store.SaveWithIdentity(path, settings)
	if saved != nil {
		saved.Close()
	}
	if err == nil {
		t.Fatal("save accepted externally modified configuration")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, external) {
		t.Fatalf("external configuration changed: %q, %v", got, err)
	}
}

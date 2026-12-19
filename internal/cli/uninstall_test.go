package cli

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/gofrs/flock"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func TestUninstallRunningCLI(t *testing.T) {
	if copyPath := os.Getenv("HYPEHOST_TEST_UNINSTALL_COPY"); copyPath != "" {
		runUninstallFixture(t, copyPath)

		return
	}

	executable, err := os.Executable()

	if err != nil {
		t.Fatal(err)
	}

	binary, err := os.ReadFile(executable)

	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	copyPath := filepath.Join(dir, "hypehost cli"+filepath.Ext(executable))

	if err := os.WriteFile(copyPath, binary, 0o755); err != nil {
		t.Fatal(err)
	}

	configHome := filepath.Join(dir, "config home")
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("APPDATA", configHome)
	t.Setenv("HYPEHOST_API_TOKEN", "")
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}

	const brokenConfig = "language = ["

	if err := os.WriteFile(path, []byte(brokenConfig), 0o600); err != nil {
		t.Fatal(err)
	}

	lock := flock.New(copyPath + ".update.lock")
	locked, err := lock.TryLock()

	if err != nil || !locked {
		t.Fatalf("could not lock the executable fixture: %v", err)
	}

	defer func() { _ = lock.Close() }()
	run := func(mode string) {
		cmd := exec.CommandContext(t.Context(), copyPath, "-test.run=^TestUninstallRunningCLI$")
		cmd.Env = append(os.Environ(), "HYPEHOST_TEST_UNINSTALL_COPY="+copyPath, "HYPEHOST_TEST_UNINSTALL_MODE="+mode)

		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("uninstalling the copied CLI (%s): %v\n%s", mode, err, output)
		}
	}

	run("busy")

	if _, err := os.Stat(copyPath); err != nil {
		t.Fatal(err)
	}

	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}

	run("remove")

	if _, err := os.Lstat(copyPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected the copied executable to be removed, got %v", err)
	}

	deadline := time.Now().Add(15 * time.Second)

	for {
		pending, err := filepath.Glob(filepath.Join(dir, ".hypehost-cli-uninstall-*"))

		if err != nil {
			t.Fatal(err)
		}

		if len(pending) == 0 {
			break
		}

		if time.Now().After(deadline) {
			t.Fatalf("the removal helper left temporary files: %q", pending)
		}

		time.Sleep(100 * time.Millisecond)
	}

	data, err := os.ReadFile(path)

	if err != nil || string(data) != brokenConfig {
		t.Fatalf("uninstall changed the saved configuration: %v", err)
	}
}

func runUninstallFixture(t *testing.T, copyPath string) {
	t.Helper()
	executable, err := os.Executable()

	if err != nil {
		t.Fatal(err)
	}

	target, err := filepath.EvalSymlinks(copyPath)

	if err != nil {
		t.Fatal(err)
	}

	executable, err = filepath.EvalSymlinks(executable)

	if err != nil || executable != target {
		t.Fatalf("expected to be running the temporary executable, got %q (%v)", executable, err)
	}

	messages, err := i18n.Load("en")

	if err != nil {
		t.Fatal(err)
	}

	output, err := executeAPICommand(t, messages, "uninstall --return json", "")

	if os.Getenv("HYPEHOST_TEST_UNINSTALL_MODE") == "busy" {
		if !errors.Is(err, hypeerrors.ErrUninstallBusy) || output != "" {
			t.Fatalf("expected a busy error with empty stdout, got %q (%v)", output, err)
		}

		return
	}

	if err != nil {
		t.Fatalf("uninstall failed: %v (cause: %v)", err, errors.Unwrap(errors.Unwrap(err)))
	}

	var result struct {
		Path    string `json:"path"`
		Removed bool   `json:"removed"`
	}

	if err := json.Unmarshal([]byte(output), &result); err != nil || !result.Removed || result.Path != target {
		t.Fatalf("invalid uninstall result %q (%v)", output, err)
	}
}

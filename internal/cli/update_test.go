package cli

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jeskesolutions/hypehost-cli/internal/update"
)

const updateFixtureBinary = "verified release executable"

func TestUpdateRunningCLI(t *testing.T) {
	if os.Getenv("HYPEHOST_TEST_UPDATE_CHILD") == "1" {
		runUpdateFixture(t)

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

	copyPath := filepath.Join(t.TempDir(), "hypehost-cli"+filepath.Ext(executable))

	if err := os.WriteFile(copyPath, binary, 0o755); err != nil {
		t.Fatal(err)
	}

	command := exec.CommandContext(t.Context(), copyPath, "-test.run=^TestUpdateRunningCLI$")
	command.Env = append(os.Environ(), "HYPEHOST_TEST_UPDATE_CHILD=1")

	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("updating the copied CLI: %v\n%s", err, output)
	}

	actual, err := os.ReadFile(copyPath)

	if err != nil {
		t.Fatal(err)
	}

	if string(actual) != updateFixtureBinary {
		t.Fatalf("the installed file differs from the verified release (%d bytes)", len(actual))
	}
}

func runUpdateFixture(t *testing.T) {
	t.Helper()
	messages := testAPIEnvironment(t)
	t.Setenv("HYPEHOST_API_TOKEN", "")
	t.Setenv("HYPEHOST_VERIFY_PROVENANCE", "0")

	const tag = "v99999.0.0"
	asset := "hypehost-cli_" + runtime.GOOS + "_" + runtime.GOARCH

	if runtime.GOOS == "windows" {
		asset += ".exe"
	}

	metadata := fmt.Sprintf(`{"tag_name":%q,"assets":[{"name":%q,"size":%d,"digest":"sha256:%x"}]}`,
		tag, asset, len(updateFixtureBinary), sha256.Sum256([]byte(updateFixtureBinary)))
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		var body string

		switch req.URL.String() {
		case "https://api.github.com/repos/jeskesolutions/hypehost-cli/releases/latest":
			body = metadata
		case "https://github.com/jeskesolutions/hypehost-cli/releases/download/" + tag + "/" + asset:
			body = updateFixtureBinary
		default:
			t.Fatalf("unexpected update request: %s", req.URL)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})

	output, err := executeAPICommand(t, messages, "update --return json", "")

	if err != nil {
		t.Fatal(err)
	}

	var result update.Result

	if err := json.Unmarshal([]byte(output), &result); err != nil {
		t.Fatalf("expected JSON update output: %v", err)
	}

	if !result.Updated || result.Version != tag || result.LatestVersion != tag {
		t.Fatalf("unexpected result from update command: %+v", result)
	}
}

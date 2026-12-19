package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
	"github.com/pelletier/go-toml/v2"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const testProfilePath = "/api/client/v1/me"

type apiTestTransport func(*http.Request) (*http.Response, error)

func (send apiTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return send(req)
}

func testProfileResponse() *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"name":"Gabriel"}`))}
}

func testAPIEnvironment(t *testing.T) i18n.Messages {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HYPEHOST_LANG", "en")
	t.Setenv("HYPEHOST_API_TOKEN", "test-token")
	t.Setenv("HYPEHOST_API_URL", "https://example.invalid/api/client")
	t.Setenv("HYPEHOST_DEBUG_LOG", "")
	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	messages, err := i18n.Current("")

	if err != nil {
		t.Fatal(err)
	}

	return messages
}

func executeAPICommand(t *testing.T, messages i18n.Messages, args, input string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := newRootCommand(messages)
	cmd.SetArgs(strings.Fields(args))
	cmd.SetIn(strings.NewReader(input))
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	err := cmd.ExecuteContext(t.Context())

	if stderr.Len() != 0 {
		t.Errorf("unexpected stderr: %q", stderr.String())
	}

	return stdout.String(), err
}

func TestAPICatalogCommands(t *testing.T) {
	messages := testAPIEnvironment(t)
	const (
		notification = "48c4cadc"
		rule         = "3f791797"
		backup       = "a8cc40c7"
		restore      = "bb629751"
		ticket       = "ca461ba2"
		cloud        = "v1/services/cloud"
		service      = cloud + "/a1b2c3d4"
		baremetal    = "v1/services/baremetal"
		metalService = baremetal + "/b2c3d4e5"
		reply        = `{"data":[{"status":"active"}]}`
	)
	cases := []struct {
		args    string
		request string
		input   string
		body    string
	}{
		{args: "notifications list", request: "GET v1/notifications"},
		{args: "notifications read " + notification, request: "POST v1/notifications/" + notification + "/read"},
		{args: "notifications read-all", request: "POST v1/notifications/read-all"},
		{args: "cloud list --page 2 --per-page 30", request: "GET " + cloud + "?page=2&per_page=30"},
		{args: "cloud show a1b2c3d4", request: "GET " + service},
		{args: "cloud power a1b2c3d4 --action restart", request: "POST " + service + "/power", body: `{"action":"restart"}`},
		{args: "cloud hostname a1b2c3d4 --hostname cloud-web-01", request: "POST " + service + "/hostname", body: `{"hostname":"cloud-web-01"}`},
		{args: "cloud volumes a1b2c3d4", request: "GET " + service + "/volumes"},
		{args: "cloud activities a1b2c3d4 --page 2", request: "GET " + service + "/activities?page=2"},
		{args: "cloud resources a1b2c3d4", request: "GET " + service + "/resources"},
		{args: "cloud metrics a1b2c3d4 --timeframe week", request: "GET " + service + "/metrics?timeframe=week"},
		{args: "cloud network show a1b2c3d4", request: "GET " + service + "/network"},
		{args: "cloud network primary a1b2c3d4 --ip 192.0.2.10", request: "POST " + service + "/network/primary", body: `{"ip":"192.0.2.10"}`},
		{
			args:    "cloud network reverse a1b2c3d4 --ip 192.0.2.10 --reverse-dns cloud-01.example.com",
			request: "POST " + service + "/network/reverse",
			body:    `{"ip":"192.0.2.10","reverse_dns":"cloud-01.example.com"}`,
		},
		{args: "cloud network bgp a1b2c3d4", request: "GET " + service + "/bgp"},
		{args: "cloud access show a1b2c3d4", request: "GET " + service + "/access"},
		{
			args:    "cloud access password a1b2c3d4 --body-file - --send-password-to-email=false",
			request: "POST " + service + "/access/password",
			input:   `{"password":"FakePassw0rd!","password_confirmation":"FakePassw0rd!","send_password_to_email":true}`,
			body:    `{"password":"FakePassw0rd!","password_confirmation":"FakePassw0rd!","send_password_to_email":false}`,
		},
		{args: "cloud access console a1b2c3d4", request: "GET " + service + "/console"},
		{args: "cloud reinstall options a1b2c3d4", request: "GET " + service + "/reinstall"},
		{
			args:    "cloud reinstall run a1b2c3d4 --template-id ubuntu-24-04 --ssh-key-ids key-01,key-02 --body-file -",
			request: "POST " + service + "/reinstall",
			input:   `{"password":"FakePassw0rd!","password_confirmation":"FakePassw0rd!"}`,
			body:    `{"password":"FakePassw0rd!","password_confirmation":"FakePassw0rd!","ssh_key_ids":["key-01","key-02"],"template_id":"ubuntu-24-04"}`,
		},
		{args: "cloud firewall show a1b2c3d4", request: "GET " + service + "/firewall"},
		{
			args:    "cloud firewall create a1b2c3d4 --type in --action ACCEPT --protocol tcp --dport 443",
			request: "POST " + service + "/firewall",
			body:    `{"action":"ACCEPT","dport":"443","protocol":"tcp","type":"in"}`,
		},
		{
			args:    "cloud firewall batch a1b2c3d4 --body-file -",
			request: "POST " + service + "/firewall/batch",
			input:   `{"rules":[{"type":"in","action":"ACCEPT","enabled":true}]}`,
			body:    `{"rules":[{"type":"in","action":"ACCEPT","enabled":true}]}`,
		},
		{
			args:    "cloud firewall options a1b2c3d4 --policy-in DROP --policy-out ACCEPT --enable",
			request: "POST " + service + "/firewall/options",
			body:    `{"enable":true,"policy_in":"DROP","policy_out":"ACCEPT"}`,
		},
		{
			args:    "cloud firewall reorder a1b2c3d4 --rules " + rule,
			request: "POST " + service + "/firewall/reorder",
			body:    `{"rules":["` + rule + `"]}`,
		},
		{
			args:    "cloud firewall update a1b2c3d4 " + rule + " --type in --action DROP",
			request: "PATCH " + service + "/firewall/" + rule,
			body:    `{"action":"DROP","type":"in"}`,
		},
		{
			args:    "cloud firewall toggle a1b2c3d4 " + rule + " --enable=false",
			request: "POST " + service + "/firewall/" + rule + "/toggle",
			body:    `{"enable":false}`,
		},
		{args: "cloud firewall delete a1b2c3d4 " + rule, request: "DELETE " + service + "/firewall/" + rule},
		{args: "cloud firewall flush a1b2c3d4", request: "DELETE " + service + "/firewall"},
		{args: "cloud rescue show a1b2c3d4", request: "GET " + service + "/rescue"},
		{args: "cloud rescue enable a1b2c3d4", request: "POST " + service + "/rescue/enable"},
		{args: "cloud rescue disable a1b2c3d4", request: "POST " + service + "/rescue/disable"},
		{
			args:    "cloud rescue execute a1b2c3d4 --action-id expand_disk",
			request: "POST " + service + "/rescue/execute",
			body:    `{"action_id":"expand_disk"}`,
		},
		{args: "cloud backups list a1b2c3d4", request: "GET " + service + "/backups"},
		{
			args:    "cloud backups create a1b2c3d4 --notes Before-upgrade",
			request: "POST " + service + "/backups",
			body:    `{"notes":"Before-upgrade"}`,
		},
		{
			args:    "cloud backups restore a1b2c3d4 " + backup + " --confirm",
			request: "POST " + service + "/backups/" + backup + "/restore",
			body:    `{"confirmed":true}`,
		},
		{args: "cloud backups restore-status a1b2c3d4 " + restore, request: "GET " + service + "/backups/restore/" + restore + "/status"},
		{args: "cloud backups delete a1b2c3d4 " + backup, request: "DELETE " + service + "/backups/" + backup},
		{args: "baremetal list --per-page 100", request: "GET " + baremetal + "?per_page=100"},
		{args: "baremetal show B2C3D4E5", request: "GET " + baremetal + "/B2C3D4E5"},
		{args: "baremetal hardware b2c3d4e5", request: "GET " + metalService + "/hardware"},
		{args: "baremetal network show b2c3d4e5", request: "GET " + metalService + "/network"},
		{
			args:    "baremetal network reverse b2c3d4e5 --ip 198.51.100.10 --reverse-dns baremetal-01.example.com",
			request: "POST " + metalService + "/network/reverse",
			body:    `{"ip":"198.51.100.10","reverse_dns":"baremetal-01.example.com"}`,
		},
		{args: "tickets list", request: "GET v1/tickets"},
		{args: "tickets show " + ticket, request: "GET v1/tickets/" + ticket},
	}

	if len(cases) != len(endpoints) {
		t.Fatalf("tested %d of %d endpoints", len(cases), len(endpoints))
	}

	for _, test := range cases {
		t.Run(test.args, func(t *testing.T) {
			calls := 0
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				request := req.Method + " " + strings.TrimPrefix(req.URL.RequestURI(), "/api/client/")

				if req.URL.Host != "example.invalid" {
					t.Errorf("unexpected HTTP host: %q", req.URL.Host)
				}

				if req.Header.Get("Authorization") != "Bearer test-token" ||
					!strings.Contains(req.Header.Get("Cache-Control"), "no-store") {
					t.Errorf("missing authorization or cache directive")
				}

				agent := req.Header.Get("User-Agent")

				if version, ok := strings.CutPrefix(agent, "HypeHost-CLI/"); !ok || version == "" {
					t.Errorf("expected a versioned User-Agent, got %q", agent)
				}

				if calls == 1 {
					if request != "GET v1/me" || req.Body != nil {
						t.Errorf("first request must retrieve the profile, got %q", request)
					}

					return testProfileResponse(), nil
				}

				if request != test.request {
					t.Errorf("got %q, want %q", request, test.request)
				}

				if req.Body != nil {
					defer func() { _ = req.Body.Close() }()
					body, err := io.ReadAll(req.Body)

					if err != nil || !sameJSON(string(body), test.body) || req.Header.Get("Content-Type") != "application/json" {
						t.Errorf("got body %q, want %q (%v)", body, test.body, err)
					}
				} else if test.body != "" {
					t.Errorf("missing body %s", test.body)
				}

				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(reply))}, nil
			})

			output, err := executeAPICommand(t, messages, test.args+" --return json", test.input)

			if err != nil {
				t.Fatal(err)
			}

			if calls != 2 || !sameJSON(output, reply) {
				t.Errorf("got %d requests and output %q", calls, output)
			}
		})
	}
}

func sameJSON(a, b string) bool {
	var first, second any

	return json.Unmarshal([]byte(a), &first) == nil &&
		json.Unmarshal([]byte(b), &second) == nil && reflect.DeepEqual(first, second)
}

func TestEndpointOutput(t *testing.T) {
	messages := testAPIEnvironment(t)
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		if req.Method == http.MethodDelete {
			return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(strings.NewReader(
				`[{"id":"48c4cadc","read_at":null,"data":{"title":"test notification"}}]`,
			)),
		}, nil
	})
	text, err := executeAPICommand(t, messages, "notifications list", "")

	if err != nil || !strings.HasPrefix(text, logo+"\n") || !strings.Contains(text, "title  test notification") {
		t.Fatalf("unexpected terminal output: %q (%v)", text, err)
	}

	yaml, err := executeAPICommand(t, messages, "notifications list --return yaml", "")

	if err != nil || !strings.HasPrefix(yaml, "- ") || !strings.Contains(yaml, "test notification") {
		t.Fatalf("unexpected YAML output: %q (%v)", yaml, err)
	}

	tomlOutput, err := executeAPICommand(t, messages, "notifications list --return toml", "")

	if err != nil {
		t.Fatal(err)
	}

	var document struct {
		Data []struct{ ID string } `toml:"data"`
	}

	if err := toml.Unmarshal([]byte(tomlOutput), &document); err != nil || len(document.Data) != 1 ||
		document.Data[0].ID != "48c4cadc" {
		t.Fatalf("unexpected TOML output: %q (%v)", tomlOutput, err)
	}

	output, err := executeAPICommand(t, messages, "cloud firewall flush a1b2c3d4 --return json", "")

	if err != nil || !sameJSON(output, `{"status":204}`) {
		t.Fatalf("unexpected HTTP 204 result: %q (%v)", output, err)
	}
}

func TestAPIOutputEscapesTerminalControls(t *testing.T) {
	messages := testAPIEnvironment(t)
	response := map[string]any{
		"name": "João\x1b\u009b\u2028\u202e",
		"dados": map[string]any{
			"descrição\u202e":     "André\r\nPérez",
			"nome com ' e \u202e": "D'Ávila\u202e",
			"path":                `C:\nova "pasta"` + "\u0085\U000e0001",
		},
	}
	data, err := json.Marshal(response)

	if err != nil {
		t.Fatal(err)
	}

	http.DefaultTransport = apiTestTransport(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})

	for _, test := range []struct {
		args  string
		label string
	}{
		{"me", `"descrição\u202e": "André\r\nPérez"`},
		{"notifications list", `descrição\u202e  André\r\nPérez`},
	} {
		t.Run(test.args, func(t *testing.T) {
			output, err := executeAPICommand(t, messages, test.args, "")

			if err != nil || !strings.Contains(output, `hello, João\x1b\u009b\u2028\u202e.`) ||
				!strings.Contains(output, test.label) || strings.IndexFunc(output, documentControl) >= 0 {
				t.Fatalf("expected escaped greeting, labels, and values, got %q (%v)", output, err)
			}
		})
	}

	for _, test := range []struct {
		format string
		decode func([]byte, any) error
	}{
		{"json", json.Unmarshal},
		{"yaml", yaml.Unmarshal},
		{"toml", toml.Unmarshal},
	} {
		t.Run(test.format, func(t *testing.T) {
			output, err := executeAPICommand(t, messages, "notifications list --return "+test.format, "")

			if err != nil || !utf8.ValidString(output) || strings.IndexFunc(output, documentControl) >= 0 {
				t.Fatalf("expected escaped %s, got %q (%v)", test.format, output, err)
			}

			var decoded map[string]any

			if err := test.decode([]byte(output), &decoded); err != nil || !reflect.DeepEqual(decoded, response) {
				t.Fatalf("expected the original data in %s, got %#v (%v)", test.format, decoded, err)
			}
		})
	}
}

func TestEndpointQuantityOutput(t *testing.T) {
	messages := testAPIEnvironment(t)
	cases := []struct {
		command    string
		response   string
		quantities []string
		number     string
	}{
		{
			command:    "cloud volumes a1b2c3d4",
			response:   `{"data":[{"name":"scsi0","size_bytes":85899345920},{"name":"scsi1","size_bytes":null}]}`,
			quantities: []string{"size  80 GiB", "size bytes  null"},
			number:     "85899345920",
		},
		{
			command: "cloud metrics a1b2c3d4",
			response: `{"data":[{"network_in_bytes_per_second":1250000,"network_out_bytes_per_second":0,
				"disk_read_bytes_per_second":2500.5,"network_capacity_bits_per_second":1000000000,"received_bits":8000}]}`,
			quantities: []string{
				"network in  10 Mbit/s",
				"network out  0 bit/s",
				"disk read  2.5 kB/s",
				"network capacity  1 Gbit/s",
				"received  8 kbit",
			},
			number: "1250000",
		},
	}

	for _, test := range cases {
		t.Run(test.command, func(t *testing.T) {
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Path == testProfilePath {
					return testProfileResponse(), nil
				}

				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(test.response)),
				}, nil
			})
			output, err := executeAPICommand(t, messages, test.command, "")

			if err != nil {
				t.Fatal(err)
			}

			for _, quantity := range test.quantities {
				if !strings.Contains(output, quantity) {
					t.Errorf("expected %q in terminal output:\n%s", quantity, output)
				}
			}

			for _, format := range []string{"json", "yaml", "toml"} {
				output, err := executeAPICommand(t, messages, test.command+" --return "+format, "")

				if err != nil || !strings.Contains(output, test.number) {
					t.Fatalf("expected original number in %s output, got %q (%v)", format, output, err)
				}

				if format == "json" && !sameJSON(output, test.response) {
					t.Errorf("JSON output changed the API data: %s", output)
				}
			}
		})
	}
}

func TestEndpointGreetingPrecedesAction(t *testing.T) {
	testAPIEnvironment(t)

	for _, test := range []struct {
		locale   string
		profile  string
		greeting string
	}{
		{"pt-BR", `{"name":"João"}`, "olá, João. vamos solicitar uma ação de energia."},
		{"en", `{"name":"João"}`, "hello, João. let's request a power action."},
		{"es", `{"name":"João"}`, "hola, João. vamos a solicitar una acción de energía."},
		{"es", `{"name":null}`, "vamos a solicitar una acción de energía."},
		{"en", `{"name":"João\u001b[31m"}`, `hello, João\x1b[31m. let's request a power action.`},
	} {
		t.Run(test.locale, func(t *testing.T) {
			t.Setenv("HYPEHOST_LANG", test.locale)
			messages, err := i18n.Load(test.locale)

			if err != nil {
				t.Fatal(err)
			}

			var stdout bytes.Buffer
			cmd := newRootCommand(messages)
			cmd.SetArgs([]string{"cloud", "power", "a1b2c3d4", "--action", "restart"})
			cmd.SetOut(&stdout)
			calls := 0
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				calls++

				if calls == 1 {
					if req.URL.Path != testProfilePath || req.Method != http.MethodGet {
						t.Errorf("expected the first request to retrieve the profile, got %s %s", req.Method, req.URL.Path)
					}

					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(test.profile))}, nil
				}

				if !strings.Contains(stdout.String(), test.greeting+"\n") {
					t.Errorf("no greeting when the action began: %q", stdout.String())
				}

				return &http.Response{StatusCode: http.StatusAccepted, Body: io.NopCloser(strings.NewReader(`{"status":"queued"}`))}, nil
			})

			if err := cmd.ExecuteContext(t.Context()); err != nil || calls != 2 {
				t.Fatalf("expected a completed action with two requests, got %d (%v)", calls, err)
			}
		})
	}
}

func TestEndpointInputErrors(t *testing.T) {
	messages := testAPIEnvironment(t)
	http.DefaultTransport = apiTestTransport(func(_ *http.Request) (*http.Response, error) {
		t.Fatal("invalid input made an HTTP request")

		return nil, nil
	})

	for _, args := range []string{
		"tickets show 123",
		"notifications read 48c4cadc-861d-4d1c-95c4-eb64598fd746",
		"cloud show g1b2c3d4",
		"cloud show a1b2c3d",
		"baremetal show b2c3d4e5f",
		"baremetal show b2c3d4e5-3615-45ab-99a4-3875875a6c72",
		"baremetal show é1234567",
		"cloud list --per-page 101",
		"cloud metrics a1b2c3d4 --timeframe forever",
		"cloud power a1b2c3d4",
		"cloud power a1b2c3d4 --action boot",
		"cloud backups delete a1b2c3d4 a8cc40c7-95c9-4a48-a644-2417be79ceee",
		"cloud backups restore-status a1b2c3d4 bb629751-08a9-44ce-be29-428f0d7fde16",
		"cloud backups restore a1b2c3d4 a8cc40c7",
		"cloud firewall delete a1b2c3d4 3f791797-0273-4093-8721-adb1ecf92015",
		"cloud firewall batch a1b2c3d4 --body-file -",
		"cloud firewall reorder a1b2c3d4 --rules 3f791797-0273-4093-8721-adb1ecf92015",
		"cloud firewall reorder a1b2c3d4 --rules 3f791797,3F791797",
	} {
		t.Run(args, func(t *testing.T) {
			if _, err := executeAPICommand(t, messages, args, `{"rules":[]}`); !errors.Is(err, hypeerrors.ErrInvalidInput) {
				t.Fatalf("expected a classified input error, got %v", err)
			}
		})
	}
}

func TestAPICommandErrorsPreserveCause(t *testing.T) {
	messages := testAPIEnvironment(t)

	for _, command := range []struct {
		args            string
		statusMessage   string
		responseMessage string
	}{
		{"me", messages.HTTPStatus, messages.InvalidResponse},
		{"notifications list", messages.APIHTTPStatus, messages.APIInvalidResponse},
	} {
		for _, test := range []struct {
			name       string
			status     int
			retryAfter string
			message    string
		}{
			{"not found", http.StatusNotFound, "", messages.APIStatusMessages["404"]},
			{"rate limited", http.StatusTooManyRequests, "", messages.APIStatusMessages["429"] + " " + messages.APIRetryLater},
			{"rate limited with retry delay", http.StatusTooManyRequests, "45", messages.APIStatusMessages["429"] + " " + fmt.Sprintf(messages.APIRetryAfter, 45)},
			{"service unavailable", http.StatusServiceUnavailable, "", messages.APIStatusMessages["503"] + " " + messages.APIRetryLater},
			{"server error", http.StatusBadGateway, "", fmt.Sprintf(messages.APIServerError, http.StatusBadGateway)},
			{"unknown status", http.StatusTeapot, "", fmt.Sprintf(command.statusMessage, http.StatusTeapot)},
		} {
			t.Run(command.args+"/"+test.name, func(t *testing.T) {
				http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
					if command.args != "me" && req.URL.Path == testProfilePath {
						return testProfileResponse(), nil
					}

					return &http.Response{
						StatusCode: test.status,
						Header:     http.Header{"Retry-After": {test.retryAfter}},
						Body:       io.NopCloser(strings.NewReader(`{"message":"private API error detail"}`)),
					}, nil
				})
				output, err := executeAPICommand(t, messages, command.args+" --return json", "")
				var status hypeerrors.HTTPError

				if !errors.Is(err, hypeerrors.ErrRequestFailed) || !errors.Is(err, hypeerrors.HTTPError(test.status)) ||
					!errors.As(err, &status) || status.StatusCode() != test.status || output != "" {
					t.Fatalf("expected a typed HTTP %d error with empty stdout, got %v and %q", test.status, err, output)
				}

				if err.Error() != test.message {
					t.Errorf("got %q, want %q", err.Error(), test.message)
				}
			})
		}
		t.Run(command.args+"/invalid JSON", func(t *testing.T) {
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				if command.args != "me" && req.URL.Path == testProfilePath {
					return testProfileResponse(), nil
				}

				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader("{invalid")),
				}, nil
			})
			_, err := executeAPICommand(t, messages, command.args+" --return json", "")
			var syntax *json.SyntaxError

			if !errors.Is(err, hypeerrors.ErrInvalidResponse) || !errors.As(err, &syntax) {
				t.Fatalf("expected a classified response error with JSON cause, got %v", err)
			}

			if err.Error() != command.responseMessage {
				t.Errorf("got %q, want %q", err.Error(), command.responseMessage)
			}
		})
	}
}

func TestAPICommandTranslations(t *testing.T) {
	for _, locale := range []string{"pt-BR", "es", "en"} {
		t.Run(locale, func(t *testing.T) {
			messages, err := i18n.Load(locale)

			if err != nil {
				t.Fatal(err)
			}

			root := newRootCommand(messages)

			for _, endpoint := range endpoints {
				cmd, remaining, err := root.Find(strings.Fields(endpoint.command))

				if err != nil || len(remaining) != 0 {
					t.Fatalf("cannot find %q: %v", endpoint.command, err)
				}

				for cmd != root {
					if strings.TrimSpace(cmd.Short) == "" {
						t.Errorf("missing description for %q", cmd.CommandPath())
					}

					cmd = cmd.Parent()
				}
			}
		})
	}
}

package cli

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func TestMenuSelectsServiceFromPaginatedList(t *testing.T) {
	for _, test := range []struct {
		command []string
		ipField string
		suffix  string
	}{
		{[]string{"cloud", "backups", "list"}, "ip", "/backups"},
		{[]string{"baremetal", "network", "show"}, "primary_ip", "/network"},
	} {
		t.Run(test.command[0], func(t *testing.T) {
			messages := testAPIEnvironment(t)
			menu := serviceTestMenu(t, messages, test.command)
			const id = "a1b2c3d4"
			collection := "/api/client/v1/services/" + test.command[0]
			target := collection + "/" + id + test.suffix
			var requests []string
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				requests = append(requests, req.Method+" "+req.URL.RequestURI())
				var body string

				switch req.URL.Path {
				case testProfilePath:
					return testProfileResponse(), nil
				case collection:
					if req.URL.Query().Get("page") == "1" {
						body = `{"data":[{"id":"12345678","hostname":"first"}],"meta":{"per_page":15,"total":16}}`
					} else {
						body = fmt.Sprintf(`{"data":[{"id":"invalid"},{"id":%q,"hostname":"São Paulo\u001b\u202e",%q:"192.0.2.10"}],"meta":{"per_page":15,"total":16}}`, id, test.ipField)
					}
				case target:
					body = `{"status":"active"}`
				default:
					return nil, fmt.Errorf("unexpected route %q", req.URL.Path)
				}

				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})

			if !strings.Contains(menu.View().Content, messages.ServiceSelectField) {
				t.Fatal("expected the form to offer a service selector")
			}

			menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			awaitServicePrompt(t, menu)
			completeServicePrompt(t, menu, tea.KeyRight)
			prompt := awaitServicePrompt(t, menu)
			view := menu.View()

			if prompt.page != 2 || prompt.more || len(prompt.options) != 1 || !view.AltScreen ||
				!strings.Contains(view.Content, `a1b2c3d4  São Paulo\x1b\u202e  192.0.2.10`) || strings.ContainsRune(view.Content, '\u202e') {
				t.Fatalf("expected escaped service metadata on page two, got %q", view.Content)
			}

			completeServicePrompt(t, menu, tea.KeyEnter)
			finishMenuRun(t, menu)

			if menu.form == nil || string(menu.form.fields[0].value) != id || menu.form.selected != 1 || len(requests) != 3 {
				t.Fatalf("selection should fill the existing form without running it: %#v, %q", menu.form, requests)
			}

			menu.form.focus(len(menu.form.fields))
			menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			finishMenuRun(t, menu)
			want := []string{
				"GET " + testProfilePath,
				"GET " + collection + "?page=1&per_page=15",
				"GET " + collection + "?page=2&per_page=15",
				"GET " + testProfilePath,
				"GET " + target,
			}

			if menu.result.err != nil || !slices.Equal(requests, want) {
				t.Fatalf("expected the action to use the selected ID, got %q (%v)", requests, menu.result.err)
			}
		})
	}
}

func TestMenuAllowsManualServiceIDWhenListIsDenied(t *testing.T) {
	messages := testAPIEnvironment(t)
	t.Setenv("HYPEHOST_API_TOKEN", "")
	menu := serviceTestMenu(t, messages, []string{"cloud", "show"})
	const token = "fixture-service-token"

	if _, err := config.Update(t.Context(), menu.configPath, func(settings *config.Settings) error {
		settings.Token = token

		return nil
	}); err != nil {
		t.Fatal(err)
	}

	var requests []string
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.URL.Path)

		if req.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		return &http.Response{StatusCode: http.StatusForbidden, Body: http.NoBody}, nil
	})
	form := menu.form
	menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	finishMenuRun(t, menu)
	settings, err := config.Read(menu.configPath)
	want := []string{testProfilePath, "/api/client/v1/services/cloud", testProfilePath}

	if err != nil || settings.Token != token || !slices.Equal(requests, want) ||
		!strings.Contains(menu.output.String(), messages.ServiceSelectForbidden) {
		t.Fatalf("expected a list permission error with the valid token still saved, got %q (%v)", menu.output.String(), err)
	}

	menu.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	menu.Update(tea.PasteMsg{Content: "a1b2c3d4"})

	if menu.form != form || menu.result != nil || !slices.Equal(menu.form.arguments(), []string{"cloud", "show", "--", "a1b2c3d4"}) {
		t.Fatal("expected to return to the service field and enter the ID manually")
	}
}

func serviceTestMenu(t *testing.T, messages i18n.Messages, command []string) *commandMenu {
	t.Helper()
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	root := newRootCommand(messages)
	root.SetContext(t.Context())
	selected, _, err := root.Find(command)

	if err != nil {
		t.Fatal(err)
	}

	menu := newCommandMenu(root, messages, path)
	menu.form = newCommandForm(selected)
	t.Cleanup(menu.stop)

	return menu
}

func awaitServicePrompt(t *testing.T, menu *commandMenu) *servicePrompt {
	t.Helper()

	for menu.prompt == nil && menu.run != nil {
		menu.Update(menu.run.next())
	}

	if menu.prompt != nil {
		if prompt, ok := menu.prompt.model.(*servicePrompt); ok {
			return prompt
		}
	}

	t.Fatalf("expected a service selector, got %q", menu.View().Content)

	return nil
}

func completeServicePrompt(t *testing.T, menu *commandMenu, code rune) {
	t.Helper()
	_, reply := menu.Update(tea.KeyPressMsg{Code: code})

	if reply == nil {
		t.Fatal("expected the service prompt to finish")
	}

	menu.Update(reply())
}

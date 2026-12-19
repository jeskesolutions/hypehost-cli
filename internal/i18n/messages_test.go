package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCurrent(t *testing.T) {
	tests := []struct {
		name   string
		env    map[string]string
		saved  string
		locale string
	}{
		{name: "default", locale: "pt-BR"},
		{
			name:   "app language overrides system locale",
			env:    map[string]string{"HYPEHOST_LANG": " ES_mx.UTF-8 ", "LC_ALL": "en_US.UTF-8"},
			saved:  "pt-BR",
			locale: "es",
		},
		{
			name:   "saved language overrides system locale",
			env:    map[string]string{"LC_ALL": "en_US.UTF-8"},
			saved:  "es",
			locale: "es",
		},
		{
			name:   "all categories override message locale",
			env:    map[string]string{"LC_ALL": "en_US.UTF-8", "LC_MESSAGES": "es_ES.UTF-8"},
			locale: "en",
		},
		{
			name:   "message locale overrides language",
			env:    map[string]string{"LC_MESSAGES": "es_ES.UTF-8", "LANG": "en_US.UTF-8"},
			locale: "es",
		},
		{name: "system language", env: map[string]string{"LANG": "en-US"}, locale: "en"},
		{
			name:   "unsupported locale falls back to portuguese",
			env:    map[string]string{"HYPEHOST_LANG": "fr-FR", "LANG": "en_US.UTF-8"},
			locale: "pt-BR",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, key := range []string{"HYPEHOST_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
				t.Setenv(key, test.env[key])
			}

			want, err := Load(test.locale)

			if err != nil {
				t.Fatal(err)
			}

			got, err := Current(test.saved)

			if err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Errorf("selected %q, want %q", Locale(test.saved), test.locale)
			}
		})
	}
}

func TestEmbeddedCatalogsContainEveryMessage(t *testing.T) {
	files, err := catalogs.ReadDir("locales")

	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		locale := strings.TrimSuffix(file.Name(), ".toml")
		t.Run(locale, func(t *testing.T) {
			t.Parallel()
			messages, err := Load(locale)

			if err != nil {
				t.Fatal(err)
			}

			fields := reflect.ValueOf(messages)

			for i := range fields.NumField() {
				field := fields.Field(i)

				if field.IsZero() || (field.Kind() == reflect.String && strings.TrimSpace(field.String()) == "") {
					key := fields.Type().Field(i).Tag.Get("toml")
					t.Errorf("missing translation for %q", key)
				}
			}

			for _, status := range []string{"400", "404", "405", "408", "409", "413", "422", "429", "503", "504"} {
				if strings.TrimSpace(messages.APIStatusMessages[status]) == "" {
					t.Errorf("missing translation for HTTP %s", status)
				}
			}
		})
	}
}

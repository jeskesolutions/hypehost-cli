package cli

import "testing"

func TestTokenPageURL(t *testing.T) {
	tests := []struct {
		name string
		base string
		want string
	}{
		{
			name: "production API",
			base: "https://app.hypehost.com.br/api/client",
			want: "https://app.hypehost.com.br/user/api-tokens",
		},
		{
			name: "custom app prefix and trailing slash",
			base: "https://panel.example.test/proxy%2Fpanel/api/client/",
			want: "https://panel.example.test/proxy%2Fpanel/user/api-tokens",
		},
		{
			name: "credentials query and fragment are omitted",
			base: "https://example:example@panel.example.test:8443/api/client?value=example#main",
			want: "https://panel.example.test:8443/user/api-tokens",
		},
		{
			name: "panel URL without API suffix",
			base: "http://localhost:8080/",
			want: "http://localhost:8080/user/api-tokens",
		},
		{
			name: "reject non-web URL",
			base: "file:///tmp/api/client",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			link, err := tokenPageURL(test.base)

			if test.want == "" {
				if err == nil {
					t.Fatal("expected an error for a non-web URL")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if link != test.want {
				t.Errorf("token page = %q, want %q", link, test.want)
			}
		})
	}
}

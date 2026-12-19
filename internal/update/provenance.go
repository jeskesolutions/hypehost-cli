package update

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

func verifyAttestation(ctx context.Context, file, tag string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "gh", "attestation", "verify", file,
		"--repo", repository,
		"--signer-workflow", repository+"/.github/workflows/ci.yml",
		"--source-ref", "refs/tags/"+tag,
		"--deny-self-hosted-runners",
	)
	environment := os.Environ()
	command.Env = make([]string, 0, len(environment))

	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")

		// Use the existing gh login for public verification and keep
		// API and publishing credentials out of the verifier environment.
		switch strings.ToUpper(name) {
		case "HYPEHOST_API_URL", "HYPEHOST_API_TOKEN", "HYPEHOST_CONFIG_PASSPHRASE", "GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN":
		default:
			command.Env = append(command.Env, entry)
		}
	}

	command.Env = append(command.Env,
		"GH_HOST=github.com", "GH_PROMPT_DISABLED=1",
		"GH_NO_UPDATE_NOTIFIER=1", "GH_NO_EXTENSION_UPDATE_NOTIFIER=1",
	)

	err := command.Run()

	if ctx.Err() != nil {
		return ctx.Err()
	}

	return err
}

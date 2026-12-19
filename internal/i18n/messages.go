// Package i18n resolves the CLI language and loads its embedded TOML catalogs.
package i18n

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

const defaultLocale = "pt-BR"

//go:embed locales/*.toml
var catalogs embed.FS

// Messages contains the CLI text for one locale. APICommands uses full
// space-separated command paths as keys and infinitive phrases as descriptions.
type Messages struct {
	Root               string `toml:"root"`
	Profile            string `toml:"profile"`
	ProfileHelp        string `toml:"profile_help"`
	Usage              string `toml:"usage"`
	Command            string `toml:"command"`
	Commands           string `toml:"commands"`
	Options            string `toml:"options"`
	Help               string `toml:"help"`
	HelpFlag           string `toml:"help_flag"`
	Completion         string `toml:"completion"`
	ShellCompletion    string `toml:"shell_completion"`
	ShellLoad          string `toml:"shell_load"`
	NoDescriptions     string `toml:"no_descriptions"`
	UseHelp            string `toml:"use_help"`
	UnknownCommand     string `toml:"unknown_command"`
	UnknownOption      string `toml:"unknown_option"`
	OptionNeedsValue   string `toml:"option_needs_value"`
	InvalidOptionValue string `toml:"invalid_option_value"`
	InvalidOption      string `toml:"invalid_option"`
	MissingToken       string `toml:"missing_token"`
	InvalidURL         string `toml:"invalid_url"`
	HTTPStatus         string `toml:"http_status"`
	RequestFailed      string `toml:"request_failed"`
	InvalidResponse    string `toml:"invalid_response"`
	WriteFailed        string `toml:"write_failed"`
	OpenInTerminal     string `toml:"open_in_terminal"`
	DebugLogHelp       string `toml:"debug_log_help"`
	DebugLogFailed     string `toml:"debug_log_failed"`
	ReturnOption       string `toml:"return_option"`
	InvalidReturn      string `toml:"invalid_return"`
	EncodeFailed       string `toml:"encode_failed"`
	Interrupted        string `toml:"interrupted"`
	ProfileTitle       string `toml:"profile_title"`
	ProfileName        string `toml:"profile_name"`
	ProfileEmail       string `toml:"profile_email"`
	ProfileLoading     string `toml:"profile_loading"`
	ConfigHelp         string `toml:"config_help"`
	ConfigSetHelp      string `toml:"config_set_help"`
	ConfigTitle        string `toml:"config_title"`
	ConfigSaved        string `toml:"config_saved"`
	ConfigURLFlag      string `toml:"config_url_flag"`
	ConfigReturnFlag   string `toml:"config_return_flag"`
	ConfigTokenFlag    string `toml:"config_token_flag"`
	ConfigFile         string `toml:"config_file"`
	ConfigFormat       string `toml:"config_format"`
	ConfigTokenSaved   string `toml:"config_token_saved"`
	ConfigTokenAbsent  string `toml:"config_token_absent"`
	ConfigPathFailed   string `toml:"config_path_failed"`
	ConfigReadFailed   string `toml:"config_read_failed"`
	ConfigSaveFailed   string `toml:"config_save_failed"`
	InvalidReturnType  string `toml:"invalid_return_type"`
	TokenPrompt        string `toml:"token_prompt"`
	TokenRequired      string `toml:"token_required"`
	PassphrasePrompt   string `toml:"passphrase_prompt"`
	PassphraseConfirm  string `toml:"passphrase_confirm"`
	PassphraseRequired string `toml:"passphrase_required"`
	PassphraseMismatch string `toml:"passphrase_mismatch"`
	EncryptFailed      string `toml:"encrypt_failed"`
	UnlockFailed       string `toml:"unlock_failed"`
	ConfigLanguage     string `toml:"config_language"`
	ConfigLanguageFlag string `toml:"config_language_flag"`
	InvalidLanguage    string `toml:"invalid_language"`

	MenuNavigation       string `toml:"menu_navigation"`
	MenuFormNavigation   string `toml:"menu_form_navigation"`
	MenuResultNavigation string `toml:"menu_result_navigation"`
	MenuRunning          string `toml:"menu_running"`
	MenuCancel           string `toml:"menu_cancel"`
	MenuExit             string `toml:"menu_exit"`
	MenuBodyInput        string `toml:"menu_body_input"`
	MenuRun              string `toml:"menu_run"`
	MenuToggle           string `toml:"menu_toggle"`
	MenuMissingArgument  string `toml:"menu_missing_argument"`
	MenuFailed           string `toml:"menu_failed"`

	ServiceSelectField      string `toml:"service_select_field"`
	ServiceSelectLoading    string `toml:"service_select_loading"`
	ServiceSelectTitle      string `toml:"service_select_title"`
	ServiceSelectEmpty      string `toml:"service_select_empty"`
	ServiceSelectNavigation string `toml:"service_select_navigation"`
	ServiceSelectPage       string `toml:"service_select_page"`
	ServiceSelectForbidden  string `toml:"service_select_forbidden"`

	DebugFlag             string `toml:"debug_flag"`
	LogFileFailed         string `toml:"log_file_failed"`
	ConfigLogFileFlag     string `toml:"config_log_file_flag"`
	ConfigLogFileEnabled  string `toml:"config_log_file_enabled"`
	ConfigLogFileDisabled string `toml:"config_log_file_disabled"`

	SetupTitle         string `toml:"setup_title"`
	SetupIntro         string `toml:"setup_intro"`
	SetupIntroLanguage string `toml:"setup_intro_language"`
	SetupIntroToken    string `toml:"setup_intro_token"`
	SetupLanguage      string `toml:"setup_language"`
	SetupLanguageHint  string `toml:"setup_language_hint"`
	SetupTokenTitle    string `toml:"setup_token_title"`
	SetupTokenGuide    string `toml:"setup_token_guide"`
	SetupBrowserFailed string `toml:"setup_browser_failed"`
	SetupComplete      string `toml:"setup_complete"`

	UpdateHelp             string `toml:"update_help"`
	UpdateLoading          string `toml:"update_loading"`
	UpdateCurrent          string `toml:"update_current"`
	UpdateApplied          string `toml:"update_applied"`
	UpdateNoRelease        string `toml:"update_no_release"`
	UpdateCheckFailed      string `toml:"update_check_failed"`
	UpdateAssetMissing     string `toml:"update_asset_missing"`
	UpdateDownloadFailed   string `toml:"update_download_failed"`
	UpdateChecksumFailed   string `toml:"update_checksum_failed"`
	UpdateProvenanceFailed string `toml:"update_provenance_failed"`
	UpdateVerifyOption     string `toml:"update_verify_option"`
	UpdateBusy             string `toml:"update_busy"`
	UpdateInstallFailed    string `toml:"update_install_failed"`

	UninstallHelp    string `toml:"uninstall_help"`
	UninstallRemoved string `toml:"uninstall_removed"`
	UninstallBusy    string `toml:"uninstall_busy"`
	UninstallFailed  string `toml:"uninstall_failed"`

	ConfigProtectTokenFlag string `toml:"config_protect_token_flag"`
	ConfigTokenProtected   string `toml:"config_token_protected"`
	ConfigTokenChanged     string `toml:"config_token_changed"`
	UnlockPrompt           string `toml:"unlock_prompt"`

	APIGreeting          string `toml:"api_greeting"`
	APIGreetingAnonymous string `toml:"api_greeting_anonymous"`

	APIArgumentCount    string `toml:"api_argument_count"`
	APIPathParameter    string `toml:"api_path_parameter"`
	APIIDFormat         string `toml:"api_id_format"`
	APILoading          string `toml:"api_loading"`
	APIHTTPStatus       string `toml:"api_http_status"`
	APIServerError      string `toml:"api_server_error"`
	APITimeout          string `toml:"api_timeout"`
	APIRetryAfter       string `toml:"api_retry_after"`
	APIRetryLater       string `toml:"api_retry_later"`
	APIChallenge        string `toml:"api_challenge"`
	APIUnauthorized     string `toml:"api_unauthorized"`
	APIUnauthorizedEnv  string `toml:"api_unauthorized_env"`
	APIInvalidResponse  string `toml:"api_invalid_response"`
	APIRequestFailed    string `toml:"api_request_failed"`
	APIPage             string `toml:"api_page"`
	APIPerPage          string `toml:"api_per_page"`
	APITimeframe        string `toml:"api_timeframe"`
	APIConfirm          string `toml:"api_confirm"`
	APIBodyFile         string `toml:"api_body_file"`
	APIField            string `toml:"api_field"`
	APIPowerAction      string `toml:"api_power_action"`
	APIInvalidParameter string `toml:"api_invalid_parameter"`
	APIConfirmRequired  string `toml:"api_confirm_required"`
	APIBodyReadFailed   string `toml:"api_body_read_failed"`
	APIInvalidBody      string `toml:"api_invalid_body"`
	APIMissingParameter string `toml:"api_missing_parameter"`
	APIRequiredFields   string `toml:"api_required_fields"`
	APIPasswordMismatch string `toml:"api_password_mismatch"`

	APIForbiddenEnv           string `toml:"api_forbidden_env"`
	APIForbiddenRemoved       string `toml:"api_forbidden_removed"`
	APIForbiddenRemovalFailed string `toml:"api_forbidden_removal_failed"`
	APIForbiddenTokenChanged  string `toml:"api_forbidden_token_changed"`

	APIStatusMessages map[string]string `toml:"api_status_messages"`
	APICommands       map[string]string `toml:"api_commands"`
}

// Current loads the catalog selected by Locale.
func Current(saved string) (Messages, error) {
	return Load(Locale(saved))
}

// ConfiguredLocale selects the supported language from HYPEHOST_LANG or the
// saved setting, in that order. An empty result indicates setup needs a language.
func ConfiguredLocale(saved string) string {
	if locale := NormalizeLocale(os.Getenv("HYPEHOST_LANG")); locale != "" {
		return locale
	}

	return NormalizeLocale(saved)
}

// Locale prefers ConfiguredLocale. It then considers the first non-empty value
// of HYPEHOST_LANG, LC_ALL, LC_MESSAGES, and LANG. Missing or unsupported
// values fall back to Brazilian Portuguese.
func Locale(saved string) string {
	if locale := ConfiguredLocale(saved); locale != "" {
		return locale
	}

	for _, key := range []string{"HYPEHOST_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		value := strings.TrimSpace(os.Getenv(key))

		if value == "" {
			continue
		}

		if locale := NormalizeLocale(value); locale != "" {
			return locale
		}

		return defaultLocale
	}

	return defaultLocale
}

// NormalizeLocale maps a language or regional locale to pt-BR, es, or en.
// An unsupported language returns an empty string.
func NormalizeLocale(value string) string {
	locale := strings.ToLower(strings.TrimSpace(value))

	if end := strings.IndexAny(locale, "-_.@"); end >= 0 {
		locale = locale[:end]
	}

	switch locale {
	case "pt":
		return defaultLocale
	case "en", "es":
		return locale
	default:
		return ""
	}
}

// Load reads the embedded catalog for a canonical locale returned by Locale
// or NormalizeLocale.
func Load(locale string) (Messages, error) {
	data, err := catalogs.ReadFile("locales/" + locale + ".toml")

	if err != nil {
		return Messages{}, hypeerrors.Wrap(err, hypeerrors.ErrTranslation, fmt.Sprintf("could not read translations for %s", locale))
	}

	var messages Messages

	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&messages); err != nil {
		return Messages{}, hypeerrors.Wrap(err, hypeerrors.ErrTranslation, fmt.Sprintf("could not decode translations for %s", locale))
	}

	return messages, nil
}

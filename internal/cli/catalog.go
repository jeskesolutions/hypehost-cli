package cli

import (
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type queryParameters uint8

const (
	pagination queryParameters = iota + 1
	metricsPeriod
)

type endpoint struct {
	command string
	method  string
	route   string
	query   queryParameters
	body    bodyParameters
	confirm bool
}

type bodyParameters struct {
	text     []string
	boolean  []string
	list     []string
	required []string
}

var firewallRuleBody = bodyParameters{
	text:     []string{"type", "action", "protocol", "description", "source", "sport", "dest", "dport"},
	boolean:  []string{"enabled"},
	required: []string{"type", "action"},
}

// endpoints connects command paths to API routes and the flags each route accepts.
// The full command paths also identify their descriptions in the locale catalogs.
var endpoints = []endpoint{
	{command: "notifications list", method: http.MethodGet, route: "v1/notifications"},
	{command: "notifications read", method: http.MethodPost, route: "v1/notifications/{id}/read"},
	{command: "notifications read-all", method: http.MethodPost, route: "v1/notifications/read-all"},

	{command: "cloud list", method: http.MethodGet, route: "v1/services/cloud", query: pagination},
	{command: "cloud show", method: http.MethodGet, route: "v1/services/cloud/{service}"},
	{
		command: "cloud power",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/power",
		body:    bodyParameters{text: []string{"action"}, required: []string{"action"}},
	},
	{
		command: "cloud hostname",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/hostname",
		body:    bodyParameters{text: []string{"hostname"}, required: []string{"hostname"}},
	},
	{command: "cloud volumes", method: http.MethodGet, route: "v1/services/cloud/{service}/volumes"},
	{command: "cloud activities", method: http.MethodGet, route: "v1/services/cloud/{service}/activities", query: pagination},
	{command: "cloud resources", method: http.MethodGet, route: "v1/services/cloud/{service}/resources"},
	{command: "cloud metrics", method: http.MethodGet, route: "v1/services/cloud/{service}/metrics", query: metricsPeriod},
	{command: "cloud network show", method: http.MethodGet, route: "v1/services/cloud/{service}/network"},
	{
		command: "cloud network primary",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/network/primary",
		body:    bodyParameters{text: []string{"ip"}, required: []string{"ip"}},
	},
	{
		command: "cloud network reverse",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/network/reverse",
		body:    bodyParameters{text: []string{"ip", "reverse_dns"}, required: []string{"ip", "reverse_dns"}},
	},
	{command: "cloud network bgp", method: http.MethodGet, route: "v1/services/cloud/{service}/bgp"},
	{command: "cloud access show", method: http.MethodGet, route: "v1/services/cloud/{service}/access"},
	{
		command: "cloud access password",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/access/password",
		body: bodyParameters{
			text:     []string{"username"},
			boolean:  []string{"send_password_to_email"},
			required: []string{"password", "password_confirmation"},
		},
	},
	{command: "cloud access console", method: http.MethodGet, route: "v1/services/cloud/{service}/console"},
	{command: "cloud reinstall options", method: http.MethodGet, route: "v1/services/cloud/{service}/reinstall"},
	{
		command: "cloud reinstall run",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/reinstall",
		body: bodyParameters{
			text:     []string{"template_id"},
			list:     []string{"ssh_key_ids"},
			required: []string{"template_id", "password", "password_confirmation"},
		},
	},
	{command: "cloud firewall show", method: http.MethodGet, route: "v1/services/cloud/{service}/firewall"},
	{
		command: "cloud firewall create",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/firewall",
		body:    firewallRuleBody,
	},
	{
		command: "cloud firewall batch",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/firewall/batch",
		body:    bodyParameters{required: []string{"rules"}},
	},
	{
		command: "cloud firewall options",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/firewall/options",
		body: bodyParameters{
			text:     []string{"policy_in", "policy_out"},
			boolean:  []string{"enable"},
			required: []string{"policy_in", "policy_out"},
		},
	},
	{
		command: "cloud firewall reorder",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/firewall/reorder",
		body:    bodyParameters{list: []string{"rules"}, required: []string{"rules"}},
	},
	{
		command: "cloud firewall update",
		method:  http.MethodPatch,
		route:   "v1/services/cloud/{service}/firewall/{rule}",
		body:    firewallRuleBody,
	},
	{
		command: "cloud firewall toggle",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/firewall/{rule}/toggle",
		body:    bodyParameters{boolean: []string{"enable"}, required: []string{"enable"}},
	},
	{
		command: "cloud firewall delete",
		method:  http.MethodDelete,
		route:   "v1/services/cloud/{service}/firewall/{rule}",
	},
	{
		command: "cloud firewall flush",
		method:  http.MethodDelete,
		route:   "v1/services/cloud/{service}/firewall",
	},
	{command: "cloud rescue show", method: http.MethodGet, route: "v1/services/cloud/{service}/rescue"},
	{command: "cloud rescue enable", method: http.MethodPost, route: "v1/services/cloud/{service}/rescue/enable"},
	{command: "cloud rescue disable", method: http.MethodPost, route: "v1/services/cloud/{service}/rescue/disable"},
	{
		command: "cloud rescue execute",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/rescue/execute",
		body:    bodyParameters{text: []string{"action_id"}, required: []string{"action_id"}},
	},
	{command: "cloud backups list", method: http.MethodGet, route: "v1/services/cloud/{service}/backups"},
	{
		command: "cloud backups create",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/backups",
		body:    bodyParameters{text: []string{"notes"}},
	},
	{
		command: "cloud backups restore",
		method:  http.MethodPost,
		route:   "v1/services/cloud/{service}/backups/{backup}/restore",
		confirm: true,
	},
	{
		command: "cloud backups restore-status",
		method:  http.MethodGet,
		route:   "v1/services/cloud/{service}/backups/restore/{restore}/status",
	},
	{
		command: "cloud backups delete",
		method:  http.MethodDelete,
		route:   "v1/services/cloud/{service}/backups/{backup}",
	},

	{command: "baremetal list", method: http.MethodGet, route: "v1/services/baremetal", query: pagination},
	{command: "baremetal show", method: http.MethodGet, route: "v1/services/baremetal/{service}"},
	{command: "baremetal hardware", method: http.MethodGet, route: "v1/services/baremetal/{service}/hardware"},
	{command: "baremetal network show", method: http.MethodGet, route: "v1/services/baremetal/{service}/network"},
	{
		command: "baremetal network reverse",
		method:  http.MethodPost,
		route:   "v1/services/baremetal/{service}/network/reverse",
		body:    bodyParameters{text: []string{"ip", "reverse_dns"}, required: []string{"ip", "reverse_dns"}},
	},

	{command: "tickets list", method: http.MethodGet, route: "v1/tickets", query: pagination},
	{command: "tickets show", method: http.MethodGet, route: "v1/tickets/{id}"},
}

// addAPICommands shares parent commands for entries with the same path prefix.
func addAPICommands(root *cobra.Command, messages i18n.Messages) {
	groups := map[string]*cobra.Command{"": root}

	for _, operation := range endpoints {
		parts := strings.Fields(operation.command)
		parent := root

		for depth, name := range parts[:len(parts)-1] {
			path := strings.Join(parts[:depth+1], " ")
			group := groups[path]

			if group == nil {
				group = &cobra.Command{Use: name, Short: messages.APICommands[path]}
				parent.AddCommand(group)
				groups[path] = group
			}

			parent = group
		}

		parent.AddCommand(newEndpointCommand(operation, parts[len(parts)-1], messages))
	}
}

package mappings

var (
	AgentBridgeUnavailableError = define("agent:bridge-connection", KindInternal, "Dotnote is unavailable. Open Dotnote and enable the agent bridge in Preferences → Integrations.")
	AgentBridgeTimeoutError     = define("agent:bridge-timeout", KindInternal, "Dotnote did not respond. Try again.")
	AgentBridgeResponseError    = define("agent:bridge-response", KindInternal, "Dotnote returned an invalid response. Try again.")
	AgentBridgeOutcomeError     = define("agent:bridge-outcome", KindInternal, "Dotnote did not confirm the result, so the change may or may not have been applied. Do not repeat it yet: check with list_notebooks, search_notes or read_note first, and ask the user whether a proposal is already waiting in Dotnote.")
	AgentBridgeToolError        = define("agent:bridge-tool", KindInternal, "Dotnote could not complete the request.")
)

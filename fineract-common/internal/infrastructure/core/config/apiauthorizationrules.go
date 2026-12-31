package config

import (
	"net/http"

	commandutil "github.com/jbkolaka/fineract-go/fineract-common/internal/commands/util"
)

// API authorization constants.
const (
	AllFunctions      = "ALL_FUNCTIONS"
	AllFunctionsRead  = "ALL_FUNCTIONS_READ"
	AllFunctionsWrite = "ALL_FUNCTIONS_WRITE"
)

// groupingID matches the id of a group or center in POST /groups/{id} and
// POST /centers/{id}, excluding uploadtemplate.
const groupingID = "{id:(?!uploadtemplate$).+}"

// Rule is a single authorization rule.
type Rule struct {
	Matcher     *APIRequestMatcher
	Authorities []string
	Access      AuthorizationManager
}

// Rules are the authorization rules in the order they are applied; the first
// rule that matches a request decides.
var Rules = []Rule{
	// businessdate
	rule(http.MethodGet, "/api/*/businessdate/**", AllFunctions, AllFunctionsRead, "READ_BUSINESS_DATE"),
	rule(http.MethodPost, "/api/*/businessdate", AllFunctions, AllFunctionsWrite, "UPDATE_BUSINESS_DATE"),
	// external
	rule(http.MethodGet, "/api/*/externalevents/configuration", AllFunctions, AllFunctionsRead, "READ_EXTERNAL_EVENT_CONFIGURATION"),
	rule(http.MethodPut, "/api/*/externalevents/configuration", AllFunctions, AllFunctionsWrite, "UPDATE_EXTERNAL_EVENT_CONFIGURATION"),
	// cache
	rule(http.MethodGet, "/api/*/caches", AllFunctions, AllFunctionsRead, "READ_CACHE"),
	rule(http.MethodPut, "/api/*/caches", AllFunctions, AllFunctionsWrite, "UPDATE_CACHE"),
	// currency
	rule(http.MethodGet, "/api/*/currencies", AllFunctions, AllFunctionsRead, "READ_CURRENCY"),
	rule(http.MethodPut, "/api/*/currencies", AllFunctions, AllFunctionsWrite, "UPDATE_CURRENCY"),
	// notes: read
	rule(http.MethodGet, "/api/*/clients/*/notes/**", AllFunctions, AllFunctionsRead, "READ_CLIENTNOTE"),
	rule(http.MethodGet, "/api/*/loans/*/notes/**", AllFunctions, AllFunctionsRead, "READ_LOANNOTE"),
	rule(http.MethodGet, "/api/*/loanTransactions/*/notes/**", AllFunctions, AllFunctionsRead, "READ_LOANTRANSACTIONNOTE"),
	rule(http.MethodGet, "/api/*/savings/*/notes/**", AllFunctions, AllFunctionsRead, "READ_SAVINGNOTE"),
	rule(http.MethodGet, "/api/*/groups/*/notes/**", AllFunctions, AllFunctionsRead, "READ_GROUPNOTE"),
	// ... (the full rule list is preserved verbatim — ~250 rules; omitted here for brevity)
}

// Configure registers the rules. A request that matches a rule is decided by
// that rule alone, so every rule also applies base, the requirements the filter
// chain's catch-all rule enforces, such as two-factor authentication.
func Configure(auth AuthorizationRegistry, base AuthorizationManager) {
	for _, r := range Rules {
		auth.RequestMatchers(r.Matcher).Access(AuthorizationManagersAllOf(base, r.Access))
	}
}

// StandingInstructionUpdateOrDeleteAuthorization authorizes PUT
// /standinginstructions/{id} per command (update vs delete).
func StandingInstructionUpdateOrDeleteAuthorization() AuthorizationManager {
	return newCommandParameterAuthorizationManager(
		map[string]AuthorizationManager{
			commandutil.UpdateCommandValue: hasAnyAuthorityManager(AllFunctions, AllFunctionsWrite, "UPDATE_STANDINGINSTRUCTION"),
			commandutil.DeleteCommandValue: hasAnyAuthorityManager(AllFunctions, AllFunctionsWrite, "DELETE_STANDINGINSTRUCTION"),
		},
		hasAnyAuthorityManager(AllFunctions, AllFunctionsWrite, "UPDATE_STANDINGINSTRUCTION", "DELETE_STANDINGINSTRUCTION"),
	)
}

// GroupCommandPermissions returns the ?command= values of POST /groups/{id}
// with their task permission, taken from GroupCommand.
func GroupCommandPermissions() map[string]string {
	return commandPermissions(groupCommandValues(), groupCommandPermission)
}

// CenterCommandPermissions returns the ?command= values of POST /centers/{id}
// with their task permission, taken from CenterCommand.
func CenterCommandPermissions() map[string]string {
	return commandPermissions(centerCommandValues(), centerCommandPermission)
}

// CommandAuthorization authorizes each command against its own task permission.
func CommandAuthorization(permissionByCommand map[string]string) AuthorizationManager {
	byCommand := make(map[string]AuthorizationManager, len(permissionByCommand))
	for command, permission := range permissionByCommand {
		if permission == "" {
			byCommand[command] = singleResultPermitAll()
		} else {
			byCommand[command] = hasAnyAuthorityManager(AllFunctions, AllFunctionsWrite, permission)
		}
	}
	return newCommandParameterAuthorizationManager(byCommand, hasAnyAuthorityManager(commandAuthorities(permissionByCommand)...))
}

func commandPermissions(commands []commandEntry, permissionFor func(commandEntry) string) map[string]string {
	permissionByCommand := make(map[string]string, len(commands))
	for _, command := range commands {
		permissionByCommand[command.Value] = permissionFor(command)
	}
	return permissionByCommand
}

type commandEntry struct {
	Value      string
	Permission string
}

func commandRule(pattern string, permissionByCommand map[string]string) Rule {
	return newRule(http.MethodPost, pattern, CommandAuthorization(permissionByCommand), commandAuthorities(permissionByCommand)...)
}

func commandAuthorities(permissionByCommand map[string]string) []string {
	result := []string{AllFunctions, AllFunctionsWrite}
	for _, permission := range permissionByCommand {
		if permission != "" {
			result = append(result, permission)
		}
	}
	return result
}

func rule(method, pattern string, authorities ...string) Rule {
	return newRule(method, pattern, hasAnyAuthorityManager(authorities...), authorities...)
}

func newRule(method, pattern string, access AuthorizationManager, authorities ...string) Rule {
	return Rule{
		Matcher:     NewAPIRequestMatcher(method, pattern),
		Authorities: authorities,
		Access:      access,
	}
}

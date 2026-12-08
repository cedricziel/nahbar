package api

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Story: assistent: Hilfe anfordern
func TestHelpListsOnlyTheToolsAndExamplesOfTheRole(t *testing.T) {
	e := newEnv(t)
	fx := e.newTenant(t)
	quoted := regexp.MustCompile(`„([^“]+)“`)

	for _, role := range []string{"field", "client", "teamlead", "office"} {
		t.Run(role, func(t *testing.T) {
			available := sortedToolNames(toolsFor(legacyCaller(role)))
			out := e.expect(t, 200, "POST", "/api/v1/assistant/chat", fx.Tokens[role], map[string]string{"message": "Was kannst du?"})

			if calls := out["toolCalls"].([]any); len(calls) != 0 {
				t.Fatalf("help ran tools: %v", calls)
			}
			reply := out["reply"].(string)
			_, rest, found := strings.Cut(reply, "Verfügbar sind: ")
			list, examples, split := strings.Cut(rest, ". Frag z. B. ")
			if !found || !split {
				t.Fatalf("reply lacks the tool list or the examples: %s", reply)
			}
			listed := strings.Split(list, ", ")
			slices.Sort(listed)
			if !slices.Equal(listed, available) {
				t.Fatalf("listed tools %v, want %v", listed, available)
			}
			shown := quoted.FindAllStringSubmatch(examples, -1)
			if len(shown) == 0 {
				t.Fatalf("no example in %s", reply)
			}
			for _, m := range shown {
				if name, _ := routeIntent(m[1], toolsFor(legacyCaller(role))); !slices.Contains(available, name) {
					t.Errorf("the example %q triggers %s, which %s may not use", m[1], name, role)
				}
			}
		})
	}
}

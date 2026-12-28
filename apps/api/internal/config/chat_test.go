package config

import "testing"

func TestChatIsOnUnlessTheOperatorSwitchesItOff(t *testing.T) {
	for value, disabled := range map[string]bool{"": false, "true": false, "false": true, "0": true} {
		t.Setenv("CHAT_ENABLED", value)
		if got := Load().ChatDisabled; got != disabled {
			t.Errorf("CHAT_ENABLED=%q: ChatDisabled = %v, want %v", value, got, disabled)
		}
	}
}

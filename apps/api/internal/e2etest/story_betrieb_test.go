//go:build e2e && deploy

package e2etest

import (
	"os"
	"os/exec"
	"testing"
)

// deployScript runs one of the checks in deploy/hive/test against the web
// image (WEB_IMAGE) or the compose file and fails with its output.
func deployScript(t *testing.T, script string, args ...string) {
	t.Helper()
	cmd := exec.Command("../../../../deploy/hive/test/"+script, args...)
	cmd.Env = os.Environ()
	output, err := cmd.CombinedOutput()
	t.Logf("%s", output)
	if err != nil {
		t.Fatal(err)
	}
}

// TestStoriesBetrieb checks the web server and the compose file as deployed:
// the real nginx.conf inside the built web image and the real compose file.
// It needs Docker and WEB_IMAGE, and for the browser checks CHROME:
//
//	WEB_IMAGE=nahbar-web:ci go test -tags 'e2e deploy' -run '^TestStoriesBetrieb$' ./internal/e2etest/
func TestStoriesBetrieb(t *testing.T) {
	if os.Getenv("WEB_IMAGE") == "" {
		t.Fatal("set WEB_IMAGE to the built nahbar-web image")
	}

	// Story: mandanten-und-zugriff: App mit Sicherheits-Headern
	t.Run("App mit Sicherheits-Headern", func(t *testing.T) {
		// HTML, scripts and proxied API answers carry the headers ...
		deployScript(t, "nginx-headers.sh")
		// ... and the browser starts the app without a CSP violation.
		deployScript(t, "nginx-browser.sh", "app")
	})

	// Story: mandanten-und-zugriff: Einbettung in fremde Seite
	t.Run("Einbettung in fremde Seite", func(t *testing.T) {
		deployScript(t, "nginx-browser.sh", "frame")
	})

	// Story: mandanten-und-zugriff: Kundensuche
	t.Run("Kundensuche", func(t *testing.T) {
		deployScript(t, "nginx-log.sh")
	})

	// Story: mandanten-und-zugriff: Fehlende Variable
	t.Run("Fehlende Variable", func(t *testing.T) {
		deployScript(t, "compose-env.sh")
	})
}

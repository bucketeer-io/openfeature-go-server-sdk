package e2e

import "testing"

// TestSecretsAvailable fails when the e2e secrets are not passed to the run,
// which is what must happen for a pull request opened from a fork.
// It never prints a value, only whether it is empty.
func TestSecretsAvailable(t *testing.T) {
	for name, value := range map[string]*string{
		"api-key":        apiKey,
		"api-key-server": apiKeyServer,
		"api-endpoint":   apiEndpoint,
	} {
		if *value == "" {
			t.Errorf("%s is empty", name)
		}
	}
}

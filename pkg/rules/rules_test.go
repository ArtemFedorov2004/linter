package rules_test

import (
	"go/token"
	"regexp"
	"testing"

	"github.com/artemfedorov/loglinter/pkg/rules"
)

func makeCall(msg string) rules.LogCall {
	return rules.LogCall{
		Pos:     token.NoPos,
		Message: msg,
	}
}

func TestCheckLowercase_Valid(t *testing.T) {
	cases := []string{
		"starting server",
		"failed to connect",
		"user authenticated",
		"",
	}
	for _, msg := range cases {
		if v := rules.CheckLowercase(makeCall(msg)); v != nil {
			t.Errorf("expected no violation for %q, got: %s", msg, v.Message)
		}
	}
}

func TestCheckLowercase_Invalid(t *testing.T) {
	cases := []string{
		"Starting server",
		"Failed to connect",
		"ERROR occurred",
	}
	for _, msg := range cases {
		if v := rules.CheckLowercase(makeCall(msg)); v == nil {
			t.Errorf("expected violation for %q, got nil", msg)
		}
	}
}

func TestCheckEnglishOnly_Valid(t *testing.T) {
	cases := []string{
		"starting server on port 8080",
		"failed to connect to database",
		"user authenticated",
	}
	for _, msg := range cases {
		if v := rules.CheckEnglishOnly(makeCall(msg)); v != nil {
			t.Errorf("expected no violation for %q, got: %s", msg, v.Message)
		}
	}
}

func TestCheckEnglishOnly_Invalid(t *testing.T) {
	cases := []string{
		"запуск сервера",
		"ошибка подключения к базе данных",
		"démarrage du serveur",
	}
	for _, msg := range cases {
		if v := rules.CheckEnglishOnly(makeCall(msg)); v == nil {
			t.Errorf("expected violation for %q, got nil", msg)
		}
	}
}

func TestCheckNoSpecialChars_Valid(t *testing.T) {
	cases := []string{
		"server started",
		"connection failed",
		"something went wrong",
		"request completed in 200ms",
		"user logged in (admin)",
	}
	for _, msg := range cases {
		if v := rules.CheckNoSpecialChars(makeCall(msg)); v != nil {
			t.Errorf("expected no violation for %q, got: %s", msg, v.Message)
		}
	}
}

func TestCheckNoSpecialChars_Invalid(t *testing.T) {
	cases := []string{
		"server started! 🚀",
		"connection failed!!!",
		"warning: something went wrong...",
		"request #completed",
		"value = [test]",
	}
	for _, msg := range cases {
		if v := rules.CheckNoSpecialChars(makeCall(msg)); v == nil {
			t.Errorf("expected violation for %q, got nil", msg)
		}
	}
}
func TestCheckNoSensitiveData_Valid(t *testing.T) {
	cases := []string{
		"user authenticated successfully",
		"re-authorization completed",
		"api request completed",
		"validated successfully",
		"starting server",
	}
	for _, msg := range cases {
		if v := rules.CheckNoSensitiveData(makeCall(msg)); v != nil {
			t.Errorf("expected no violation for %q, got: %s", msg, v.Message)
		}
	}
}

func TestCheckNoSensitiveData_Invalid(t *testing.T) {
	cases := []string{
		"user password: admin123",
		"api_key=supersecret",
		"token: abc123",
		"secret value stored",
		"storing credential for user",
	}
	for _, msg := range cases {
		if v := rules.CheckNoSensitiveData(makeCall(msg)); v == nil {
			t.Errorf("expected violation for %q, got nil", msg)
		}
	}
}

func TestCheckNoSensitiveData_ExtraPatterns(t *testing.T) {
	cardPattern := regexp.MustCompile(`(?i)card.?number`)
	ssnPattern := regexp.MustCompile(`(?i)\bssn\b`)

	cases := []struct {
		msg     string
		wantHit bool
	}{
		{"card number exposed", true},
		{"card-number: 1234", true},
		{"ssn verification failed", true},
		{"user logged in", false},
		{"card details saved", false},
	}

	for _, tc := range cases {
		v := rules.CheckNoSensitiveData(makeCall(tc.msg), cardPattern, ssnPattern)
		if tc.wantHit && v == nil {
			t.Errorf("expected violation for %q, got nil", tc.msg)
		}
		if !tc.wantHit && v != nil {
			t.Errorf("expected no violation for %q, got: %s", tc.msg, v.Message)
		}
	}
}

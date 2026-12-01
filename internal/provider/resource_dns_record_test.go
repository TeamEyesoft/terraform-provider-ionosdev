package provider

import "testing"

func TestTxtValue(t *testing.T) {
	for content, want := range map[string]string{
		`v=spf1 -all`:                     `v=spf1 -all`,
		`"v=spf1 -all"`:                   `v=spf1 -all`,
		` "v=spf1 -all" `:                 `v=spf1 -all`,
		`"v=DKIM1; k=rsa; p=MIIB" "AQAB"`: `v=DKIM1; k=rsa; p=MIIBAQAB`,
		`"say \"hi\"" "a\\b"`:             `say "hi"a\b`,
		`"unterminated`:                   `"unterminated`,
		`"a" b`:                           `"a" b`,
		`""`:                              ``,
	} {
		if got := txtValue(content); got != want {
			t.Errorf("txtValue(%s) = %q, want %q", content, got, want)
		}
	}
}

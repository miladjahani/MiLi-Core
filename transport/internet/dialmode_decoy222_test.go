package internet

import "testing"

func TestCheckDialMode(t *testing.T) {
	for _, tc := range []struct {
		in    string
		decoy bool
		embed bool
		name  string
		ttl   int
	}{
		{"", false, false, "", 0},
		{"oob.0;ttl.1,10", false, false, "", 0},
		{"mili.hcaptcha.com", true, false, "", 0},
		{"mili.auto.hcaptcha.com", true, false, "", 0},
		{"mili.17.a.b.example.com", true, false, "", 0},
		{"mili.swap.md5.hcaptcha.com", true, false, "", 0},
		{"mili.fullhello.md5.hcaptcha.com", true, false, "", 0},
		{"mili.embed.a.com", true, true, "a.com", 1},
		{"mili.strict.embed.9.A.com", true, true, "a.com", 9},
		{"Decoy222.auto.chatgpt.com", true, false, "", 0},
		{"decoy222.embed.a.com", true, true, "a.com", 1},
	} {
		o, err := CheckDialMode(tc.in)
		if err != nil || (o != nil) != tc.decoy {
			t.Errorf("%q: %v, %v", tc.in, o, err)
			continue
		}
		if o != nil && (o.Embedded() != tc.embed || tc.embed && (o.EmbedName() != tc.name || o.EmbedTTL() != tc.ttl)) {
			t.Errorf("%q: embed %v, name %q, ttl %d", tc.in, o.Embedded(), o.EmbedName(), o.EmbedTTL())
		}
	}
	for _, in := range []string{
		"mili", "mili.auto", "mili.auto.", "mili.0.a.com", "mili.256.a.com",
		"mili.auto.1.2.3.4", "mili.auto.a.com.", "mili.auto.a b.com", "mili..a.com",
		"mili.auto.a.com;", "mili.auto.a.com;oob.0", "ttl.1;mili.auto.a.com",
		"mili.auto.a.com;mili.5.b.com", "mili.embed", "mili.embed.ipopt.a.com",
		"mili.embed.md5.a.com", "mili.embed.auto-ipopt.a.com", "mili.embed.a.com;ttl.1",
	} {
		if _, err := CheckDialMode(in); err == nil {
			t.Errorf("%q must be refused", in)
		}
	}
}

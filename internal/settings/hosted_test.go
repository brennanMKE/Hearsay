package settings

import "testing"

func TestHostedSaysWhoGetsTheWords(t *testing.T) {
	at := func(kind string, urls ...string) (list []Translator) {
		for _, u := range urls {
			list = append(list, Translator{Kind: kind, Server: Server{URL: u}})
		}
		return list
	}
	const claude = "https://api.anthropic.com/v1"
	local := at("", "http://127.0.0.1:1234/v1")
	for _, c := range []struct {
		name string
		list []Translator
		want string
	}{
		{"this computer", at("", "http://127.0.0.1:1234/v1", "http://localhost:1/v1", "http://[::1]:1/v1"), HostedNone},
		{"private networks", at("", "http://192.168.1.5:1/v1", "https://10.0.0.2/v1", "http://100.64.0.1/v1", "http://mac.example.ts.net/v1", "http://[fd00::1]/v1"), HostedNone},
		{"Anthropic", at(Anthropic, claude), HostedAnthropic},
		{"Anthropic, by address", at("", "https://API.Anthropic.com/v1"), HostedAnthropic},
		{"Anthropic only as a spare", append(local, at(Anthropic, claude)...), HostedAnthropic},
		{"Anthropic first", append(at(Anthropic, claude), local...), HostedAnthropic},
		{"another company", at("", "https://models.example.com/v1"), HostedCompany},
		{"a public address", at("", "https://203.0.113.7/v1"), HostedCompany},
		{"a name like Anthropic's", at("", "https://notanthropic.com/v1", "https://anthropic.com.example.net/v1"), HostedCompany},
		{"a name like a private one", at("", "https://ts.net.example.com/v1", "https://localhost.example.com/v1"), HostedCompany},
		{"a gateway", at(Anthropic, "http://127.0.0.1:9/v1"), HostedCompany},
		{"Anthropic and another", append(at(Anthropic, claude), at("", "https://models.example.com/v1")...), HostedCompany},
		{"another and Anthropic", append(at("", "https://models.example.com/v1"), at(Anthropic, claude)...), HostedCompany},
	} {
		if got := (Settings{Translator: c.list}).Hosted(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

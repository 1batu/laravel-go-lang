package lang

import "testing"

func TestParseQuality(t *testing.T) {
	tests := []struct {
		name   string
		params string
		want   float64
		ok     bool
	}{
		{name: "q zero", params: "q=0", want: 0, ok: true},
		{name: "q zero with decimals", params: "q=0.0", want: 0, ok: true},
		{name: "spaces around key and value", params: " q = 0.5 ", want: 0.5, ok: true},
		{name: "tabs around q zero", params: "\tq\t=\t0\t", want: 0, ok: true},
		{name: "uppercase Q", params: "Q=1", want: 1, ok: true},
		{name: "q above one", params: "q=1.5", want: 0, ok: false},
		{name: "negative q", params: "q=-0.1", want: 0, ok: false},
		{name: "non numeric q", params: "q=bogus", want: 0, ok: false},
		{name: "empty q value", params: "q=", want: 0, ok: false},
		{name: "first broken q rejects the header part", params: "q=bogus;q=0.25", want: 0, ok: false},
		{name: "parameter that is not q", params: "charset=utf-8", want: 1, ok: true},
		{name: "parameter without equals", params: "foo", want: 1, ok: true},
		{name: "empty params", params: "", want: 1, ok: true},
		{name: "q after another parameter", params: "charset=utf-8; q=0.25", want: 0.25, ok: true},
		{name: "spaced q zero after another parameter", params: "level=1; q = 0", want: 0, ok: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseQuality(tc.params)
			if ok != tc.ok || got != tc.want {
				t.Errorf("parseQuality(%q) = (%v, %v), want (%v, %v)", tc.params, got, ok, tc.want, tc.ok)
			}
		})
	}
}

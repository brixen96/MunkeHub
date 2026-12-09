package main

import "testing"

func TestSiteFromAPI(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "public guild link (API port 4711 -> website 4712)",
			in:   "http://87.62.99.97:4711",
			want: "http://87.62.99.97:4712",
		},
		{
			name: "LAN hostname",
			in:   "http://brixmedia.local:4711",
			want: "http://brixmedia.local:4712",
		},
		{
			name: "localhost",
			in:   "http://localhost:4711",
			want: "http://localhost:4712",
		},
		{
			name: "no port -> website port",
			in:   "http://brixmedia.local",
			want: "http://brixmedia.local:4712",
		},
		{
			name: "already the website port is left alone",
			in:   "http://87.62.99.97:4712",
			want: "http://87.62.99.97:4712",
		},
		{
			name: "path and query are dropped",
			in:   "http://brixmedia.local:4711/api/v1?x=1",
			want: "http://brixmedia.local:4712",
		},
		{
			name: "garbage falls back to the guild link",
			in:   "not a url",
			want: defaultAPI,
		},
		{
			name: "empty falls back to the guild link",
			in:   "",
			want: defaultAPI,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := siteFromAPI(tc.in); got != tc.want {
				t.Errorf("siteFromAPI(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

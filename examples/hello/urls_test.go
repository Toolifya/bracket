package main

import "testing"

func TestExampleRouteURLs(t *testing.T) {
	urls := URLs{}
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"health", urls.Health(), "/health"},
		{"user", urls.UserShow("42"), "/users/42"},
		{"escaped user", urls.UserShow("a/b"), "/users/a%2Fb"},
		{"file", urls.File("a/b.txt"), "/files/a/b.txt"},
		{"media", urls.Media("episode-1.mp4"), "/media/episode-1.mp4"},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %q, want %q", test.name, test.got, test.want)
		}
	}
}

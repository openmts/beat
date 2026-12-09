package server

import (
	"encoding/json"
	"strings"
	"testing"

	"beat/internal/domain"
)

func TestNodeJSONDoesNotExposeInterfaces(t *testing.T) {
	node := domain.Node{
		Hostname: "edge-01",
		Interfaces: []domain.NetworkInterface{
			{Name: "eth0", Addresses: []string{"10.0.0.10/24"}, MAC: "52:54:00:12:34:56"},
		},
	}
	body, err := json.Marshal(node)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensitive := range []string{"interfaces", "10.0.0.10", "52:54:00:12:34:56"} {
		if strings.Contains(string(body), sensitive) {
			t.Fatalf("node JSON exposes sensitive interface data %q: %s", sensitive, body)
		}
	}
}

func TestMaskIPAddress(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "IPv4", input: "192.168.1.66", want: "192.*.*.66"},
		{name: "public IPv4", input: "203.0.113.42", want: "203.*.*.42"},
		{name: "IPv4 CIDR", input: "10.20.30.0/24", want: "10.*.*.0/24"},
		{name: "IPv6", input: "2603:c024:18:75ee:0:78cc:f3e5:99a0", want: "2603:c024:*:*:*:*:f3e5:99a0"},
		{name: "compressed IPv6", input: "2001:db8::1", want: "2001:db8:*:*:*:*:0:1"},
		{name: "bracketed IPv6", input: "[2001:db8::1]", want: "[2001:db8:*:*:*:*:0:1]"},
		{name: "IPv4-mapped IPv6", input: "::ffff:192.0.2.1", want: "192.*.*.1"},
		{name: "hostname", input: "edge-01", want: "edge-01"},
		{name: "empty", input: "", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maskIPAddress(test.input); got != test.want {
				t.Fatalf("maskIPAddress(%q) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

func TestPublicNodeMasksIPAddresses(t *testing.T) {
	node := domain.Node{
		Hostname: "edge-01",
		Address:  "192.168.1.66",
		Labels: map[string]string{
			"ip":     "2603:c024:18:75ee:0:78cc:f3e5:99a0",
			"region": "cn-east",
		},
	}
	public := publicNode(node)
	if public.Address != "192.*.*.66" {
		t.Fatalf("public address = %q, want masked IPv4", public.Address)
	}
	if public.Labels["ip"] != "2603:c024:*:*:*:*:f3e5:99a0" {
		t.Fatalf("public IPv6 label = %q, want masked IPv6", public.Labels["ip"])
	}
	if public.Labels["region"] != "cn-east" {
		t.Fatalf("non-IP label changed: %q", public.Labels["region"])
	}
	if node.Labels["ip"] != "2603:c024:18:75ee:0:78cc:f3e5:99a0" {
		t.Fatal("publicNode modified the source labels")
	}

	body, err := json.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	for _, sensitive := range []string{"192.168.1.66", "2603:c024:18:75ee:0:78cc:f3e5:99a0"} {
		if strings.Contains(string(body), sensitive) {
			t.Fatalf("public node JSON exposes raw IP %q: %s", sensitive, body)
		}
	}
}

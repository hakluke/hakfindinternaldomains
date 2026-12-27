package main

import (
	"net"
	"testing"
)

func TestHasInternalIPChecksEveryResolvedAddress(t *testing.T) {
	cidrs := parseReservedCIDRs()
	ips := []net.IP{
		net.ParseIP("8.8.8.8"),
		net.ParseIP("10.1.2.3"),
	}
	if !hasInternalIP(ips, cidrs) {
		t.Fatal("expected a later private address to be treated as internal")
	}
}

func TestHasInternalIPIgnoresPublicOnlyAnswers(t *testing.T) {
	cidrs := parseReservedCIDRs()
	ips := []net.IP{
		net.ParseIP("8.8.8.8"),
		net.ParseIP("1.1.1.1"),
	}
	if hasInternalIP(ips, cidrs) {
		t.Fatal("did not expect public-only addresses to be treated as internal")
	}
}

func TestIsInternalIPCoversCGNATAndExistingRanges(t *testing.T) {
	cidrs := parseReservedCIDRs()
	cases := []struct {
		ip       string
		internal bool
	}{
		{"100.64.0.1", true},
		{"100.127.255.254", true},
		{"100.63.255.255", false},
		{"100.128.0.0", false},
		{"10.0.0.1", true},
		{"192.168.1.1", true},
		{"172.16.0.1", true},
		{"127.0.0.1", true},
		{"169.254.1.1", true},
		{"192.0.2.1", true},
		{"198.51.100.1", true},
		{"203.0.113.1", true},
		{"224.0.0.1", true},
		{"240.0.0.1", true},
		{"8.8.8.8", false},
	}
	for _, tc := range cases {
		got := isInternalIP(net.ParseIP(tc.ip), cidrs)
		if got != tc.internal {
			t.Errorf("%s: got internal=%v, want %v", tc.ip, got, tc.internal)
		}
	}
}

func TestIsInternalIPCoversPrivateIPv6(t *testing.T) {
	cidrs := parseReservedCIDRs()
	cases := []struct {
		ip       string
		internal bool
	}{
		{"::1", true},
		{"fc00::1", true},
		{"fd12:3456:789a::1", true},
		{"fe80::1", true},
		{"2001:4860:4860::8888", false},
	}
	for _, tc := range cases {
		got := isInternalIP(net.ParseIP(tc.ip), cidrs)
		if got != tc.internal {
			t.Errorf("%s: got internal=%v, want %v", tc.ip, got, tc.internal)
		}
	}
}

func TestHasInternalIPDetectsIPv6WhenFirstAddressIsPublic(t *testing.T) {
	cidrs := parseReservedCIDRs()
	ips := []net.IP{
		net.ParseIP("2001:4860:4860::8888"),
		net.ParseIP("fd00::1"),
	}
	if !hasInternalIP(ips, cidrs) {
		t.Fatal("expected a later unique-local IPv6 address to be treated as internal")
	}
}

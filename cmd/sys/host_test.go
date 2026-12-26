package sys

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseAddHostInput_MultiHostMultiLine(t *testing.T) {
	input := `10.40.81.10 zlpdev-ratelimiter.zalopay.vn zlpdev-ratelimit-api.zalopay.vn
10.30.94.60 zlpstg-ratelimit-api.zalopay.vn zlpstg-ratelimit.zalopay.vn
10.30.94.60 ratelimit.zalopay.vn ratelimit-api.zalopay.vn`

	groups, unassignedIPs, unassignedDomains := parseAddHostInput(input)

	if len(unassignedIPs) != 0 {
		t.Fatalf("expected 0 unassigned IPs, got: %v", unassignedIPs)
	}
	if len(unassignedDomains) != 0 {
		t.Fatalf("expected 0 unassigned domains, got: %v", unassignedDomains)
	}
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got: %d", len(groups))
	}

	expected := []HostInputGroup{
		{
			IP:      "10.40.81.10",
			Domains: []string{"zlpdev-ratelimiter.zalopay.vn", "zlpdev-ratelimit-api.zalopay.vn"},
		},
		{
			IP:      "10.30.94.60",
			Domains: []string{"zlpstg-ratelimit-api.zalopay.vn", "zlpstg-ratelimit.zalopay.vn"},
		},
		{
			IP:      "10.30.94.60",
			Domains: []string{"ratelimit.zalopay.vn", "ratelimit-api.zalopay.vn"},
		},
	}

	if !reflect.DeepEqual(groups, expected) {
		t.Errorf("groups mismatch.\nGot: %+v\nWant: %+v", groups, expected)
	}
}

func TestParseAddHostInput_MultiHostSingleLineFlattened(t *testing.T) {
	// In terminal paste when newlines are converted to spaces by single-line input
	input := "10.40.81.10 zlpdev-ratelimiter.zalopay.vn zlpdev-ratelimit-api.zalopay.vn 10.30.94.60 zlpstg-ratelimit-api.zalopay.vn zlpstg-ratelimit.zalopay.vn 10.30.94.60 ratelimit.zalopay.vn ratelimit-api.zalopay.vn"

	groups, unassignedIPs, unassignedDomains := parseAddHostInput(input)

	if len(unassignedIPs) != 0 || len(unassignedDomains) != 0 {
		t.Fatalf("expected no unassigned items, got IPs: %v, doms: %v", unassignedIPs, unassignedDomains)
	}
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got: %d", len(groups))
	}

	if groups[0].IP != "10.40.81.10" || len(groups[0].Domains) != 2 {
		t.Errorf("group 0 mismatch: %+v", groups[0])
	}
	if groups[1].IP != "10.30.94.60" || len(groups[1].Domains) != 2 {
		t.Errorf("group 1 mismatch: %+v", groups[1])
	}
	if groups[2].IP != "10.30.94.60" || len(groups[2].Domains) != 2 {
		t.Errorf("group 2 mismatch: %+v", groups[2])
	}
}

func TestParseAddHostInput_WithCommentsAndURLs(t *testing.T) {
	input := `# Header comment
127.0.0.1 https://dev.local/ http://test.local # trailing comment
192.168.1.1 router.internal`

	groups, _, _ := parseAddHostInput(input)

	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got: %d", len(groups))
	}

	expected := []HostInputGroup{
		{
			IP:      "127.0.0.1",
			Domains: []string{"dev.local", "test.local"},
		},
		{
			IP:      "192.168.1.1",
			Domains: []string{"router.internal"},
		},
	}

	if !reflect.DeepEqual(groups, expected) {
		t.Errorf("groups mismatch.\nGot: %+v\nWant: %+v", groups, expected)
	}
}

func TestParseAddHostInput_SingleDomainFirstThenIP(t *testing.T) {
	input := "example.com 1.2.3.4"

	groups, unassignedIPs, unassignedDomains := parseAddHostInput(input)

	if len(groups) != 1 {
		t.Fatalf("expected 1 group, got %d", len(groups))
	}
	if len(unassignedIPs) != 0 || len(unassignedDomains) != 0 {
		t.Fatalf("expected 0 unassigned items")
	}
	if groups[0].IP != "1.2.3.4" || len(groups[0].Domains) != 1 || groups[0].Domains[0] != "example.com" {
		t.Errorf("unexpected group: %+v", groups[0])
	}
}

func TestParseAddHostInput_OnlyIP(t *testing.T) {
	input := "192.168.1.100"

	groups, unassignedIPs, unassignedDomains := parseAddHostInput(input)

	if len(groups) != 0 {
		t.Fatalf("expected 0 groups, got %d", len(groups))
	}
	if len(unassignedIPs) != 1 || unassignedIPs[0] != "192.168.1.100" {
		t.Errorf("unexpected unassignedIPs: %v", unassignedIPs)
	}
	if len(unassignedDomains) != 0 {
		t.Errorf("expected 0 unassigned domains, got %v", unassignedDomains)
	}
}

func TestParseAddHostInput_OnlyDomains(t *testing.T) {
	input := "foo.local bar.local"

	groups, unassignedIPs, unassignedDomains := parseAddHostInput(input)

	if len(groups) != 0 {
		t.Fatalf("expected 0 groups, got %d", len(groups))
	}
	if len(unassignedIPs) != 0 {
		t.Errorf("expected 0 unassigned IPs, got %v", unassignedIPs)
	}
	if len(unassignedDomains) != 2 || unassignedDomains[0] != "foo.local" || unassignedDomains[1] != "bar.local" {
		t.Errorf("unexpected unassignedDomains: %v", unassignedDomains)
	}
}

func TestApplyHostInputGroups_AddUpdateAndSkip(t *testing.T) {
	existing := []HostEntry{
		{IP: "120.138.64.69", Domain: "bcalert-cfgtool.zalopay.vn"},
		{IP: "10.40.81.10", Domain: "same.zalopay.vn"},
		{IP: "10.30.94.60", Domain: "untouched.zalopay.vn"},
	}

	groups := []HostInputGroup{
		{
			IP: "10.50.26.30",
			Domains: []string{
				"bcalert-cfgtool.zalopay.vn", // UPDATE existing IP
				"new-service.zalopay.vn",     // ADD new domain
			},
		},
		{
			IP: "10.40.81.10",
			Domains: []string{
				"same.zalopay.vn", // SKIP exact duplicate
			},
		},
	}

	updated, changes, skipped := applyHostInputGroups(existing, groups)

	if len(skipped) != 1 || skipped[0].Domain != "same.zalopay.vn" {
		t.Fatalf("expected 1 skipped entry for same.zalopay.vn, got: %+v", skipped)
	}

	if len(changes) != 2 {
		t.Fatalf("expected 2 changes, got %d: %+v", len(changes), changes)
	}

	if changes[0].Action != hostActionUpdate || changes[0].OldIP != "120.138.64.69" || changes[0].IP != "10.50.26.30" || changes[0].Domain != "bcalert-cfgtool.zalopay.vn" {
		t.Errorf("unexpected update change: %+v", changes[0])
	}
	if changes[1].Action != hostActionAdd || changes[1].IP != "10.50.26.30" || changes[1].Domain != "new-service.zalopay.vn" {
		t.Errorf("unexpected add change: %+v", changes[1])
	}

	// Ensure no duplicate domain remains for bcalert-cfgtool.zalopay.vn
	var bcalertCount int
	var bcalertIP string
	for _, e := range updated {
		if e.Domain == "bcalert-cfgtool.zalopay.vn" {
			bcalertCount++
			bcalertIP = e.IP
		}
	}
	if bcalertCount != 1 || bcalertIP != "10.50.26.30" {
		t.Errorf("expected exactly 1 entry for bcalert-cfgtool.zalopay.vn with IP 10.50.26.30, got count=%d ip=%s", bcalertCount, bcalertIP)
	}
	if len(updated) != 4 {
		t.Errorf("expected 4 total entries after update+add, got %d: %+v", len(updated), updated)
	}
}

func TestFormatHostChangesPreview_IncludesActionColumn(t *testing.T) {
	changes := []hostChange{
		{Action: hostActionUpdate, OldIP: "120.138.64.69", IP: "10.50.26.30", Domain: "bcalert-cfgtool.zalopay.vn"},
		{Action: hostActionAdd, IP: "10.50.26.30", Domain: "new-service.zalopay.vn"},
	}

	out := formatHostChangesPreview(changes)
	for _, want := range []string{"ACTION", "IP", "DOMAIN", "[UPDATE]", "[ADD]", "120.138.64.69 -> 10.50.26.30", "bcalert-cfgtool.zalopay.vn", "new-service.zalopay.vn"} {
		if !strings.Contains(out, want) {
			t.Errorf("preview output missing %q:\n%s", want, out)
		}
	}
}



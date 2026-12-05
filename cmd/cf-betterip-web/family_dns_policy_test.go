package main

import "testing"

func TestCompleteFamilyDNSResultsPublishesOnlyCompleteFamilies(t *testing.T) {
	tests := []struct {
		name          string
		results       []IPTestResult
		wantV4        bool
		wantV6        bool
		wantPublish   int
		wantPublishV4 int
		wantPublishV6 int
	}{
		{
			name: "IPv4 complete but IPv6 short: publish A only",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "192.0.2.2", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
			},
			wantV4: true, wantV6: false, wantPublish: 2, wantPublishV4: 2,
		},
		{
			name: "IPv6 complete but IPv4 short: publish AAAA only",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
				{IP: "2001:db8::2", IPVersion: 6},
			},
			wantV4: false, wantV6: true, wantPublish: 2, wantPublishV6: 2,
		},
		{
			name: "both families short: publish neither family",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
			},
			wantV4: false, wantV6: false, wantPublish: 0,
		},
		{
			name: "both families complete: publish both families",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "192.0.2.2", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
				{IP: "2001:db8::2", IPVersion: 6},
			},
			wantV4: true, wantV6: true, wantPublish: 4, wantPublishV4: 2, wantPublishV6: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			publishable, ipv4Complete, ipv6Complete := completeFamilyDNSResults(tt.results, 2, 2)
			if ipv4Complete != tt.wantV4 || ipv6Complete != tt.wantV6 {
				t.Fatalf("family completeness = v4:%t v6:%t, want v4:%t v6:%t", ipv4Complete, ipv6Complete, tt.wantV4, tt.wantV6)
			}
			if len(publishable) != tt.wantPublish {
				t.Fatalf("publishable count = %d, want %d; results=%+v", len(publishable), tt.wantPublish, publishable)
			}
			if countFamily(publishable, 4) != tt.wantPublishV4 || countFamily(publishable, 6) != tt.wantPublishV6 {
				t.Fatalf("published families differ from plan: %+v", publishable)
			}
		})
	}
}

func TestCompleteFamilyDNSResultsAllowsSingleFamilyMode(t *testing.T) {
	tests := []struct {
		name        string
		results     []IPTestResult
		ipv4Target  int
		ipv6Target  int
		wantV4      bool
		wantV6      bool
		wantPublish int
	}{
		{
			name: "IPv4 only",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "192.0.2.2", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
			},
			ipv4Target: 2, ipv6Target: 0,
			wantV4: true, wantV6: true, wantPublish: 2,
		},
		{
			name: "IPv6 only",
			results: []IPTestResult{
				{IP: "192.0.2.1", IPVersion: 4},
				{IP: "2001:db8::1", IPVersion: 6},
				{IP: "2001:db8::2", IPVersion: 6},
			},
			ipv4Target: 0, ipv6Target: 2,
			wantV4: true, wantV6: true, wantPublish: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			publishable, ipv4Complete, ipv6Complete := completeFamilyDNSResults(tt.results, tt.ipv4Target, tt.ipv6Target)
			if ipv4Complete != tt.wantV4 || ipv6Complete != tt.wantV6 {
				t.Fatalf("family completeness = v4:%t v6:%t, want v4:%t v6:%t", ipv4Complete, ipv6Complete, tt.wantV4, tt.wantV6)
			}
			if len(publishable) != tt.wantPublish {
				t.Fatalf("publishable count = %d, want %d; results=%+v", len(publishable), tt.wantPublish, publishable)
			}
			for _, result := range publishable {
				if (tt.ipv4Target == 0 && result.IPVersion == 4) || (tt.ipv6Target == 0 && result.IPVersion == 6) {
					t.Fatalf("disabled family IPv%d entered DNS publish plan: %+v", result.IPVersion, result)
				}
			}
		})
	}
}

func TestBuildDNSSyncTargetsLeavesAAAAEmptyWhenIPv4OnlyResultsArePassed(t *testing.T) {
	credential := CloudflareCredentialConfig{ID: "credential-main", Name: "Main", AuthType: "api_token", APIToken: "token"}
	settings := Settings{
		CloudflareCredentials: []CloudflareCredentialConfig{credential},
		DNSTargets: []DNSTargetConfig{{
			ID: "target-both", Name: "Both", RootDomain: "example.com", ZoneID: "zone-1",
			RecordName: "speed.example.com", RecordFamily: "both", CredentialID: credential.ID, Enabled: true,
		}},
	}
	results := []IPTestResult{{IP: "192.0.2.10", IPVersion: 4}}

	targets, err := buildDNSSyncTargets(settings, results)
	if err != nil {
		t.Fatalf("buildDNSSyncTargets() error = %v", err)
	}
	if len(targets) != 2 {
		t.Fatalf("targets = %+v, want A and AAAA plans", targets)
	}
	for _, target := range targets {
		switch target.RecordType {
		case "A":
			if len(target.IPs) != 1 || target.IPs[0] != "192.0.2.10" {
				t.Fatalf("A target IPs = %v, want only the validated IPv4", target.IPs)
			}
		case "AAAA":
			if len(target.IPs) != 0 {
				t.Fatalf("AAAA target IPs = %v, want empty so existing records are untouched", target.IPs)
			}
		default:
			t.Fatalf("unexpected DNS record type %q", target.RecordType)
		}
	}
}

func TestCombineIndependentReportsKeepsVerifiedAWhenAAAAFails(t *testing.T) {
	a := DNSSyncReport{ConfirmedRecords: 10, TotalTargets: 3, TargetResults: []DNSTargetSyncResult{{TargetID: "mixed", PlannedRecords: 10, ConfirmedRecords: 10}}, PlannedByIP: map[string]int{"192.0.2.10": 1}, ConfirmedByIP: map[string]int{"192.0.2.10": 1}}
	aaaa := DNSSyncReport{TotalTargets: 3, TargetResults: []DNSTargetSyncResult{{TargetID: "mixed", PlannedRecords: 10, Error: "AAAA sync failed"}}, PlannedByIP: map[string]int{"2001:db8::10": 1}}
	out := combineFamilyDNSReports(a, aaaa)
	if out.TotalTargets != 3 || out.ConfirmedRecords != 10 || len(out.TargetResults) != 1 || out.TargetResults[0].Status != "partial" || !out.ConfirmedIPs["192.0.2.10"] || out.ConfirmedIPs["2001:db8::10"] {
		t.Fatalf("unexpected independent sync report: %+v", out)
	}
}

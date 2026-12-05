package main

import "strings"

// Merge by DNS target ID so a mixed A/AAAA target is counted once.
func combineFamilyDNSReports(reports ...DNSSyncReport) DNSSyncReport {
	out := DNSSyncReport{ConfirmedIPs: map[string]bool{}, ConfirmedByIP: map[string]int{}, PlannedByIP: map[string]int{}}
	indexes := map[string]int{}
	for _, report := range reports {
		if report.TotalTargets > out.TotalTargets {
			out.TotalTargets = report.TotalTargets
		}
		out.ConfirmedRecords += report.ConfirmedRecords
		for ip, n := range report.ConfirmedByIP {
			out.ConfirmedByIP[ip] += n
		}
		for ip, n := range report.PlannedByIP {
			out.PlannedByIP[ip] += n
		}
		for _, target := range report.TargetResults {
			i, ok := indexes[target.TargetID]
			if !ok {
				i = len(out.TargetResults)
				indexes[target.TargetID] = i
				out.TargetResults = append(out.TargetResults, DNSTargetSyncResult{TargetID: target.TargetID, TargetName: target.TargetName})
			}
			row := &out.TargetResults[i]
			row.ConfirmedRecords += target.ConfirmedRecords
			row.PlannedRecords += target.PlannedRecords
			if target.Error != "" {
				row.Error = strings.Trim(strings.Join([]string{row.Error, target.Error}, " | "), " |")
			}
		}
	}
	for i := range out.TargetResults {
		r := &out.TargetResults[i]
		switch {
		case r.Error == "" && r.PlannedRecords > 0 && r.PlannedRecords == r.ConfirmedRecords:
			r.Status = "confirmed"
			out.ConfirmedTargets++
		case r.ConfirmedRecords > 0:
			r.Status = "partial"
		default:
			r.Status = "failed"
		}
	}
	for ip, n := range out.PlannedByIP {
		if n > 0 && n == out.ConfirmedByIP[ip] {
			out.ConfirmedIPs[ip] = true
		}
	}
	return out
}

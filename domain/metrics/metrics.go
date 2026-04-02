package metrics

import "time"

// GlobalMetrics represents the platform-wide metrics snapshot
// broadcast via REST and WebSocket
type GlobalMetrics struct {
	Timestamp time.Time `json:"timestamp"`

	// Visibility metrics
	TotalAuditsDone    int     `json:"total_audits_done"`
	AvgAEOScore        float64 `json:"avg_aeo_score"`
	AvgGEOScore        float64 `json:"avg_geo_score"`
	AvgDVIScore        float64 `json:"avg_dvi_score"`

	// Security metrics
	TotalHallucinations       int `json:"total_hallucinations"`
	HallucinationsDetected    int `json:"hallucinations_detected"`
	HallucinationsResolved    int `json:"hallucinations_resolved"`
	HallucinationsBySourceAI  map[string]int `json:"hallucinations_by_source_ai"`

	// Agent metrics
	ActiveAgentRuns  int `json:"active_agent_runs"`
	TotalAgentRuns   int `json:"total_agent_runs"`
	FailedAgentRuns  int `json:"failed_agent_runs"`

	// Platform metrics
	TotalCompanies   int `json:"total_companies"`
	ActiveFunctions  int `json:"active_functions"`
	ConnectedClients int `json:"connected_ws_clients"`
}

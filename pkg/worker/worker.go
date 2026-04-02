package worker

import (
	"context"
	"database/sql"
	"time"

	appmetrics "aeo-backend/pkg/metrics"

	"github.com/rs/zerolog/log"
)

// stuckTaskTable defines a DB table where tasks can get stuck in "running" state.
type stuckTaskTable struct {
	name    string
	timeout time.Duration // tasks running longer than this are considered stuck
}

var agentTaskTables = []stuckTaskTable{
	{name: "vision_forensic_tasks", timeout: 30 * time.Minute},
	{name: "semantic_auditor_tasks", timeout: 30 * time.Minute},
	{name: "osint_tracker_tasks", timeout: 30 * time.Minute},
	{name: "gov_liaison_tasks", timeout: 30 * time.Minute},
	{name: "predictive_coord_tasks", timeout: 30 * time.Minute},
	{name: "ai_ambassadors_tasks", timeout: 30 * time.Minute},
	{name: "maap_tasks", timeout: 60 * time.Minute},
	{name: "hallucination_forensic_tasks", timeout: 30 * time.Minute},
	{name: "legal_ai_guard_tasks", timeout: 30 * time.Minute},
}

// Worker runs periodic background jobs.
type Worker struct {
	db            *sql.DB
	cleanupTick   time.Duration
}

// New creates a Worker. cleanupInterval is how often stuck-task cleanup runs.
func New(db *sql.DB, cleanupInterval time.Duration) *Worker {
	return &Worker{db: db, cleanupTick: cleanupInterval}
}

// Start launches all background goroutines and blocks until ctx is cancelled.
func (w *Worker) Start(ctx context.Context) {
	log.Info().Dur("interval", w.cleanupTick).Msg("worker: starting stuck-task cleanup")

	ticker := time.NewTicker(w.cleanupTick)
	defer ticker.Stop()

	// Run once immediately on startup
	w.cleanupStuckTasks(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("worker: shutting down")
			return
		case <-ticker.C:
			w.cleanupStuckTasks(ctx)
		}
	}
}

// cleanupStuckTasks marks long-running tasks as failed across all agent task tables.
func (w *Worker) cleanupStuckTasks(ctx context.Context) {
	for _, t := range agentTaskTables {
		cutoff := time.Now().Add(-t.timeout)
		result, err := w.db.ExecContext(ctx,
			`UPDATE `+t.name+`
			    SET status = 'failed', completed_at = NOW()
			  WHERE status = 'running'
			    AND created_at < $1`,
			cutoff,
		)
		if err != nil {
			log.Warn().Err(err).Str("table", t.name).Msg("worker: stuck-task cleanup failed")
			continue
		}
		rows, _ := result.RowsAffected()
		if rows > 0 {
			log.Info().Str("table", t.name).Int64("recovered", rows).Msg("worker: recovered stuck tasks")
			appmetrics.StuckTasksRecovered.WithLabelValues(t.name).Add(float64(rows))
		}
	}
}

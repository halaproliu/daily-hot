package hotspots

import (
	"context"
	"database/sql"
	_ "embed"
	"strings"
	"time"
)

//go:embed schema.sql
var schema string

type Store struct {
	DB *sql.DB
}

func (s Store) Migrate(ctx context.Context) error {
	for _, statement := range strings.Split(strings.TrimSpace(schema), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := s.DB.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) Save(ctx context.Context, snapshot Snapshot) error {
	if err := snapshot.Validate(); err != nil {
		return err
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	key := []any{snapshot.Date, snapshot.Platform}
	// Acquire the snapshot's row lock before replacing its topics.
	_, err = tx.ExecContext(ctx, `INSERT INTO snapshots (snapshot_date, platform, updated_ms, sample)
		VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE updated_ms = updated_ms`,
		snapshot.Date, snapshot.Platform, snapshot.UpdatedAt.UnixMilli(), snapshot.Sample)
	if err != nil {
		return err
	}
	var isSample bool
	var updatedMS int64
	err = tx.QueryRowContext(ctx, `SELECT sample, updated_ms FROM snapshots WHERE snapshot_date = ? AND platform = ? FOR UPDATE`, key...).Scan(&isSample, &updatedMS)
	if err != nil {
		return err
	}
	if (!isSample && snapshot.Sample) || (isSample == snapshot.Sample && updatedMS > snapshot.UpdatedAt.UnixMilli()) {
		return nil
	}
	_, err = tx.ExecContext(ctx, `UPDATE snapshots SET updated_ms = ?, sample = ? WHERE snapshot_date = ? AND platform = ?`,
		snapshot.UpdatedAt.UnixMilli(), snapshot.Sample, snapshot.Date, snapshot.Platform)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM topics WHERE snapshot_date = ? AND platform = ?`, key...); err != nil {
		return err
	}
	for _, topic := range snapshot.Topics {
		_, err = tx.ExecContext(ctx, `INSERT INTO topics
			(snapshot_date, platform, topic_id, title, metric_value, position, rank_change) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			snapshot.Date, snapshot.Platform, topic.ID, topic.Title, topic.Value, topic.Rank, topic.Change)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s Store) Dates(ctx context.Context) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT DISTINCT DATE_FORMAT(snapshot_date, '%Y-%m-%d') AS day
		FROM snapshots ORDER BY day DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	dates := []string{}
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, err
		}
		dates = append(dates, date)
	}
	return dates, rows.Err()
}

func (s Store) Snapshots(ctx context.Context, date string) ([]Snapshot, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT s.platform, s.updated_ms, s.sample, t.topic_id, t.title,
		t.metric_value, t.position, t.rank_change
		FROM snapshots s JOIN topics t USING (snapshot_date, platform)
		WHERE s.snapshot_date = ? ORDER BY s.platform, t.position`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Snapshot{}
	for rows.Next() {
		var platform string
		var timestamp int64
		var sample bool
		var topic Topic
		if err := rows.Scan(&platform, &timestamp, &sample, &topic.ID, &topic.Title, &topic.Value, &topic.Rank, &topic.Change); err != nil {
			return nil, err
		}
		if len(result) == 0 || result[len(result)-1].Platform != platform {
			result = append(result, Snapshot{Date: date, Platform: platform, UpdatedAt: time.UnixMilli(timestamp).UTC(), Sample: sample})
		}
		current := &result[len(result)-1]
		current.Topics = append(current.Topics, topic)
	}
	return result, rows.Err()
}

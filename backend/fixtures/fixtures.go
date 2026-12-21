package fixtures

import (
	"context"
	_ "embed"
	"encoding/json"

	"daily-hot/backend/hotspots"
)

//go:embed snapshots.json
var data []byte

func Seed(ctx context.Context, store hotspots.Store) error {
	var snapshots []hotspots.Snapshot
	if err := json.Unmarshal(data, &snapshots); err != nil {
		return err
	}
	for _, snapshot := range snapshots {
		if err := store.Save(ctx, snapshot); err != nil {
			return err
		}
	}
	return nil
}

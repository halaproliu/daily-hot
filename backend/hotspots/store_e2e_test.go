package hotspots

import (
	"context"
	"testing"
	"time"

	"daily-hot/backend/internal/testdb"
)

func mysqlTestStore(t *testing.T) Store {
	t.Helper()
	db, _ := testdb.Open(t, "RELANG_TEST_MYSQL_DSN")
	store := Store{DB: db}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestMySQLSnapshotE2E(t *testing.T) {
	store := mysqlTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	day, previous := "2091-01-02", "2091-01-01"
	initial := testSnapshot(day)
	if err := store.Save(ctx, testSnapshot(previous)); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(ctx, initial); err != nil {
		t.Fatal(err)
	}
	updated := testSnapshot(day)
	updated.Sample = false
	updated.Topics[0].Title = "实时榜单"
	updated.Topics = updated.Topics[:1]
	for _, item := range []Snapshot{updated, updated, initial} {
		if err := store.Save(ctx, item); err != nil {
			t.Fatal(err)
		}
	}
	// MySQL aborts a write after the transaction has removed the prior topic rows.
	_, err := store.DB.ExecContext(ctx, `CREATE TRIGGER relang_test_reject_topic BEFORE INSERT ON topics FOR EACH ROW
		BEGIN IF NEW.title = 'rollback-test' THEN SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'rollback test'; END IF; END`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := store.DB.Exec("DROP TRIGGER relang_test_reject_topic"); err != nil {
			t.Error(err)
		}
	})
	invalid := testSnapshot(day)
	invalid.Sample = false
	invalid.Topics[1].Title = "rollback-test"
	if err := store.Save(ctx, invalid); err == nil {
		t.Fatal("expected MySQL to reject the write")
	}
	rows, err := store.Snapshots(ctx, day)
	if err != nil || len(rows) != 1 || len(rows[0].Topics) != 1 || rows[0].Sample || rows[0].Topics[0].Title != "实时榜单" {
		t.Fatalf("replacement or rollback failed: %+v %v", rows, err)
	}
	old, err := store.Snapshots(ctx, previous)
	if err != nil || len(old) != 1 || len(old[0].Topics) != 2 {
		t.Fatalf("historical snapshot changed: %+v %v", old, err)
	}
}

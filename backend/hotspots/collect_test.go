package hotspots

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBeijingSchedule(t *testing.T) {
	for _, test := range []struct {
		utc, want string
		failure   bool
	}{
		{"2026-12-18T23:59:00Z", "2026-12-19T00:00:00Z", false},
		{"2026-12-19T00:00:00Z", "2026-12-20T00:00:00Z", false},
		{"2026-12-19T00:01:00Z", "2026-12-19T00:16:00Z", true},
		{"2026-12-19T15:50:00Z", "2026-12-20T00:00:00Z", true},
	} {
		now, _ := time.Parse(time.RFC3339, test.utc)
		if found := retryAt(now, test.failure).UTC().Format(time.RFC3339); found != test.want {
			t.Errorf("at %s got %s, want %s", test.utc, found, test.want)
		}
	}
}

func TestFeedParsing(t *testing.T) {
	for _, test := range []struct {
		name, body string
		ok         bool
	}{
		{"valid", `{"date":"2026-12-19","topics":[{"id":"1","title":"新热点","value":"100万"}]}`, true},
		{"stale", `{"date":"2026-12-18","topics":[{"id":"1"}]}`, false},
		{"empty", `{"date":"2026-12-19","topics":[]}`, false},
		{"invalid", "Bad JSON", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("date") != "2026-12-19" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Error("expected date query and configured token")
				}
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			topics, err := fetchTopics(context.Background(), FeedClient(), Feed{URL: server.URL, Token: "test-token"}, "2026-12-19")
			if (err == nil) != test.ok || test.ok && (len(topics) != 1 || topics[0].Title != "新热点") {
				t.Fatalf("unexpected topics or error: %+v %v", topics, err)
			}
		})
	}
}

func TestCollectionMySQLE2E(t *testing.T) {
	store := mysqlTestStore(t)
	ctx := context.Background()
	now := time.Date(2093, 2, 8, 8, 0, 0, 0, beijing)
	day := now.Format(DateLayout)

	prior := testSnapshot("2093-02-07")
	prior.Platform = "google"
	prior.Sample = false
	prior.UpdatedAt = now.AddDate(0, 0, -1)
	if err := store.Save(ctx, prior); err != nil {
		t.Fatal(err)
	}

	// Keep the focused E2E repeatable on the dedicated test database.
	for _, statement := range []string{"DELETE FROM topics WHERE snapshot_date = ?", "DELETE FROM snapshots WHERE snapshot_date = ?"} {
		if _, err := store.DB.ExecContext(ctx, statement, day); err != nil {
			t.Fatal(err)
		}
	}
	calls := make(map[string]int)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		title := "今日新榜"
		calls[r.URL.Path]++
		if r.URL.Path == "/google" {
			if calls[r.URL.Path] == 1 {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			title = "重试成功"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"date": r.URL.Query().Get("date"), "topics": []Topic{{ID: "second", Title: title, Value: "200万"}},
		})
	}))
	defer upstream.Close()
	feeds := make(map[string]Feed)
	for _, platform := range Platforms {
		feeds[platform.ID] = Feed{URL: upstream.URL + "/" + platform.ID}
	}
	collector := Collector{Store: store, Client: FeedClient(), Feeds: feeds}
	if err := collector.Collect(ctx, now); err == nil {
		t.Fatal("expected one initial feed failure")
	}
	old, err := store.Snapshots(ctx, prior.Date)
	if err != nil || len(old) != 1 || !knownPlatform(old[0].Platform) || len(old[0].Topics) != 2 {
		t.Fatalf("expected historical snapshot to survive: %+v %v", old, err)
	}
	if err := collector.Collect(ctx, now.Add(retryInterval)); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(Handler(store))
	defer server.Close()
	response, err := http.Get(server.URL + "/api/snapshots?date=" + day)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body BoardResponse
	err = json.NewDecoder(response.Body).Decode(&body)
	if err != nil || response.StatusCode != 200 || len(body.Snapshots) != 6 ||
		body.Snapshots[1].Sample || body.Snapshots[1].Topics[0].Title != "重试成功" ||
		body.Snapshots[1].Topics[0].Change != 1 || calls["/douyin"] != 1 || calls["/google"] != 2 {
		t.Fatalf("unexpected collection result or retry: %+v, calls %v (%v)", body, calls, err)
	}
}

package hotspots

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

const googleRSSFixture = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:ht="https://trends.google.com/trending/rss"><channel>
<item><title>Winter Solstice</title><ht:approx_traffic>50,000+</ht:approx_traffic></item>
<item><title> winter  solstice </title><ht:approx_traffic>20,000+</ht:approx_traffic></item>
<item><title>Snow forecast &amp; alerts</title></item>
</channel></rss>`

func TestOfficialFeedConfiguration(t *testing.T) {
	env := map[string]string{
		"HOTSPOTS_GOOGLE_REGION": " jp ", "HOTSPOTS_DOUYIN_CLIENT_KEY": "fixture-key",
		"HOTSPOTS_DOUYIN_CLIENT_SECRET": "fixture-secret",
		"HOTSPOTS_TIKTOK_URL":           "http://127.0.0.1:8080/tiktok",
	}
	get := func(key string) string { return env[key] }
	feeds, err := ConfiguredFeeds(get)
	if err != nil || len(feeds) != 3 || feeds["google"].region != "JP" || feeds["douyin"].douyin == nil {
		t.Fatalf("official and licensed feeds did not coexist: %v", err)
	}
	env["HOTSPOTS_GOOGLE_URL"] = "https://example.com/daily"
	if _, err := ConfiguredFeeds(get); err == nil {
		t.Fatal("conflicting Google settings were accepted")
	}
	delete(env, "HOTSPOTS_GOOGLE_URL")
	env["HOTSPOTS_GOOGLE_REGION"] = "US-CA"
	if _, err := ConfiguredFeeds(get); err == nil {
		t.Fatal("an unsupported region format was accepted")
	}
	env["HOTSPOTS_GOOGLE_REGION"] = "US"
	delete(env, "HOTSPOTS_DOUYIN_CLIENT_SECRET")
	if _, err := ConfiguredFeeds(get); err == nil {
		t.Fatal("incomplete Douyin credentials were accepted")
	}
}

func TestGoogleRSSParsing(t *testing.T) {
	topics, err := parseGoogleRSS([]byte(googleRSSFixture), "US")
	if err != nil || len(topics) != 2 {
		t.Fatalf("parse returned %d topics: %v", len(topics), err)
	}
	if topics[0].Title != "Winter Solstice" || topics[0].Value != "50,000+" ||
		topics[1].Title != "Snow forecast & alerts" || topics[1].Value != "—" {
		t.Fatalf("source order, titles, or traffic changed: %+v", topics)
	}
	if topics[0].ID != titleID("US", " winter  solstice ") || topics[0].ID == titleID("JP", topics[0].Title) {
		t.Fatal("topic identity should be stable within the configured region")
	}
	if _, err := parseGoogleRSS([]byte("<html>unavailable</html>"), "US"); err == nil {
		t.Fatal("HTML was accepted as a live feed")
	}
}

func TestDouyinTokenCache(t *testing.T) {
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.ParseMultipartForm(1024) != nil ||
			r.FormValue("grant_type") != "client_credential" || r.FormValue("client_key") != "fixture-key" ||
			r.FormValue("client_secret") != "fixture-secret" {
			t.Error("incorrect token form")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":{"error_code":"0","access_token":"fixture-%d","expires_in":"7200"}}`, requests.Add(1))
	}))
	defer upstream.Close()
	auth := &douyinAuth{key: "fixture-key", secret: "fixture-secret", tokenURL: upstream.URL}
	for _, expected := range []string{"fixture-1", "fixture-1", "fixture-2"} {
		if expected == "fixture-2" {
			auth.expiresAt = time.Now()
		}
		token, err := auth.accessToken(context.Background(), FeedClient())
		if err != nil || token != expected {
			t.Fatalf("expected cached or refreshed token: %v", err)
		}
	}
	if requests.Load() != 2 {
		t.Fatalf("got %d token requests, want 2", requests.Load())
	}
}

func TestOfficialFeedsMySQLE2E(t *testing.T) {
	store := mysqlTestStore(t)
	ctx := context.Background()
	now := time.Date(2094, 2, 8, 8, 0, 0, 0, beijing)
	date := now.Format(DateLayout)
	for _, query := range []string{"DELETE FROM topics WHERE snapshot_date = ?", "DELETE FROM snapshots WHERE snapshot_date = ?"} {
		if _, err := store.DB.ExecContext(ctx, query, date); err != nil {
			t.Fatal(err)
		}
	}
	var douyinRequests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /trending/rss", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "geo=US" {
			t.Errorf("unexpected Google RSS query: %s", r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(googleRSSFixture))
	})
	mux.HandleFunc("POST /oauth/client_token/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"error_code":0,"access_token":"fixture-token","expires_in":7200}}`))
	})
	mux.HandleFunc("GET /hotsearch/sentences/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("access-token") != "fixture-token" || r.URL.RawQuery != "" {
			t.Error("incorrect Douyin hot words request")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if douyinRequests.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"data":{"error_code":28001003}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"error_code":0,"list":[{"sentence":"冬日穿搭","hot_level":923456},{"sentence":"周末活动","hot_level":0}]}}`))
	})
	upstream := httptest.NewServer(mux)
	defer upstream.Close()
	collector := Collector{
		Store: store, Client: FeedClient(),
		Feeds: map[string]Feed{
			"google": {URL: upstream.URL + "/trending/rss", region: "US"},
			"douyin": {URL: upstream.URL + "/hotsearch/sentences/", douyin: &douyinAuth{
				key: "fixture-key", secret: "fixture-secret", tokenURL: upstream.URL + "/oauth/client_token/",
			}},
		},
	}
	if err := collector.Collect(ctx, now); err == nil {
		t.Fatal("an application-level Douyin error should fail that platform")
	}
	first, err := store.Snapshots(ctx, date)
	if err != nil || len(first) != 1 || first[0].Platform != "google" {
		t.Fatalf("first run should only include Google: %+v %v", first, err)
	}
	if err := collector.Collect(ctx, now.Add(retryInterval)); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(Handler(store))
	defer server.Close()
	response, err := http.Get(server.URL + "/api/snapshots?date=" + date)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var board BoardResponse
	if err := json.NewDecoder(response.Body).Decode(&board); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 200 || board.Date != date || len(board.Snapshots) != 2 {
		t.Fatalf("expected two platform snapshots: %+v", board)
	}
	for _, snapshot := range board.Snapshots {
		ranks := make([]int, 0, len(snapshot.Topics))
		for _, topic := range snapshot.Topics {
			ranks = append(ranks, topic.Rank)
		}
		if snapshot.Sample || !slices.Equal(ranks, []int{1, 2}) {
			t.Fatalf("invalid actual snapshot: %+v", snapshot)
		}
	}
	if board.Snapshots[0].Topics[0].Value != "923456" || board.Snapshots[1].Topics[0].Value != "50,000+" {
		t.Fatalf("dashboard values lost their source units: %+v", board.Snapshots)
	}
}

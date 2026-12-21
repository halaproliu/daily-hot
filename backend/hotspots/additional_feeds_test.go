package hotspots

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const tikTokResponse = `{"code":0,"data":{"list":[
	{"hashtag_id":"902","hashtag_name":"#weekend","rank_position":2},
	{"hashtag_id":"901","hashtag_name":"winter","rank_position":"1","views":75000},
	{"hashtag_id":"901","hashtag_name":"winter","rank_position":3,"views":75000}
]}}`

const reelsResponse = `{"success":true,"reels":[
	{"id":"500","shortcode":"fixture1","caption":"周末\n公园","play_count":7800},
	{"id":"501","shortcode":"fixture2","caption":"","play_count":null}
]}`

func TestAdditionalFeedConfig(t *testing.T) {
	env := map[string]string{
		"HOTSPOTS_TIKTOK_ADVERTISER_ID": "123", "HOTSPOTS_TIKTOK_ACCESS_TOKEN": "fixture",
		"HOTSPOTS_WEIBO_DATAXAPI_KEY": "fixture-dx", "HOTSPOTS_WEIBO_DATAXAPI_MAX_PRICE": "0.002",
	}
	get := func(key string) string { return env[key] }
	feeds, err := ConfiguredFeeds(get)
	if err != nil || len(feeds) != 2 || feeds["tiktok"].tiktok.country != "US" || feeds["weibo"].dataX.board != "hot_search" {
		t.Fatalf("unexpected provider configuration: %v", err)
	}
	env["HOTSPOTS_WEIBO_DATAXAPI_MAX_PRICE"] = "NaN"
	if _, err := ConfiguredFeeds(get); err == nil {
		t.Fatal("invalid charge cap accepted")
	}
	selected, err := ConfiguredFeed(get, "tiktok")
	if err != nil || len(selected) != 1 || selected["tiktok"].tiktok == nil {
		t.Fatalf("targeted collection consulted another platform: %v", err)
	}
	for _, platform := range []string{"reels", "nonexistent"} {
		if _, err := ConfiguredFeed(get, platform); err == nil {
			t.Fatalf("accepted unavailable platform %s", platform)
		}
	}
	env["HOTSPOTS_TIKTOK_URL"] = "https://example.com/trends"
	if _, err := ConfiguredFeed(get, "tiktok"); err == nil {
		t.Fatal("conflicting TikTok feeds accepted")
	}
}

func TestTikTokTrendsRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.Header.Get("Access-Token") != "test-token" ||
			query.Get("advertiser_id") != "123" || query.Get("country_code") != "GB" ||
			query.Get("date_range") != "1DAY" || query.Get("discovery_type") != "HASHTAG" {
			t.Error("wrong TikTok Business parameters")
		}
		_, _ = w.Write([]byte(tikTokResponse))
	}))
	defer server.Close()
	topics, err := fetchTopics(context.Background(), FeedClient(), Feed{
		URL: server.URL, Token: "test-token", tiktok: &tikTokDiscovery{advertiser: "123", country: "GB"},
	}, "2026-12-19")
	if err != nil || len(topics) != 2 || topics[0].ID != "GB:901" || topics[0].Title != "#winter" ||
		topics[0].Value != "75000" || topics[1].Value != "—" {
		t.Fatalf("ranked hashtags or views mismatch: %+v %v", topics, err)
	}
}

func writeDataXFixture(w http.ResponseWriter, day, platform string) {
	items := []map[string]any{
		{"name": "居家灵感", "id": "topic-2", "heat": 200},
		{"name": "通勤穿搭", "id": "topic-1", "heat": 999},
	}
	if platform == "weibo" {
		items = []map[string]any{
			{"name": "置顶"},
			{"name": "周末电影", "rank": 2, "heat": 200},
			{"name": "冬日市集", "rank": 1, "heat": 999},
		}
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code": "ok", "data": map[string]any{"items": items},
		"meta": map[string]any{"result_status": "complete", "fetched_at": day + "T08:00:00+08:00"},
	})
}

func TestDataXTrendsRequest(t *testing.T) {
	day := "2026-12-19"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture" || r.Header.Get("X-Max-Price") != "0.002" ||
			r.Header.Get("Idempotency-Key") != "relang-weibo-hot_search-"+day || r.URL.RawQuery != "board=hot_search" {
			t.Error("wrong DataXAPI request or charge controls")
		}
		writeDataXFixture(w, day, "weibo")
	}))
	defer server.Close()
	feed := Feed{URL: server.URL, Token: "fixture", dataX: &dataXBoard{platform: "weibo", board: "hot_search", maxPrice: "0.002"}}
	topics, err := fetchTopics(context.Background(), FeedClient(), feed, day)
	if err != nil || len(topics) != 2 || topics[0].Title != "冬日市集" || topics[0].Value != "999" {
		t.Fatalf("unexpected Weibo ranking: %+v %v", topics, err)
	}
	replayed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeDataXFixture(w, "2026-12-18", "weibo") }))
	defer replayed.Close()
	feed.URL = replayed.URL
	if _, err := fetchTopics(context.Background(), FeedClient(), feed, day); err == nil {
		t.Fatal("snapshot from a different day was accepted")
	}
}

func TestRecentReelsRequest(t *testing.T) {
	feeds, err := ConfiguredFeed(func(name string) string {
		if name == "HOTSPOTS_REELS_SCRAPECREATORS_KEY" {
			return "fixture-key"
		}
		return ""
	}, "reels")
	if err != nil || !feeds["reels"].reels {
		t.Fatalf("Reels credential does not configure its provider: %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "fixture-key" || r.URL.RawQuery != "" {
			t.Error("wrong Reels request")
		}
		_, _ = w.Write([]byte(reelsResponse))
	}))
	defer server.Close()
	feed := feeds["reels"]
	feed.URL = server.URL
	topics, err := fetchTopics(context.Background(), FeedClient(), feed, "2026-12-19")
	if err != nil || len(topics) != 2 || topics[0].Title != "周末 公园" || topics[0].Value != "7800" ||
		topics[1].Title != "Reel · 501" || topics[1].Value != "—" {
		t.Fatalf("unexpected Reels normalized data: %+v %v", topics, err)
	}
}

func TestAdditionalFeedsMySQLE2E(t *testing.T) {
	store := mysqlTestStore(t)
	ctx := context.Background()
	now := time.Date(2094, 3, 1, 8, 0, 0, 0, beijing)
	day := now.Format(DateLayout)
	for _, query := range []string{"DELETE FROM topics WHERE snapshot_date = ?", "DELETE FROM snapshots WHERE snapshot_date = ?"} {
		if _, err := store.DB.ExecContext(ctx, query, day); err != nil {
			t.Fatal(err)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tiktok", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(tikTokResponse)) })
	mux.HandleFunc("GET /weibo", func(w http.ResponseWriter, _ *http.Request) { writeDataXFixture(w, day, "weibo") })
	mux.HandleFunc("GET /xiaohongshu", func(w http.ResponseWriter, _ *http.Request) { writeDataXFixture(w, day, "xiaohongshu") })
	mux.HandleFunc("GET /reels", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(reelsResponse)) })
	upstream := httptest.NewServer(mux)
	defer upstream.Close()
	collector := Collector{Store: store, Client: FeedClient(), Feeds: map[string]Feed{
		"tiktok":      {URL: upstream.URL + "/tiktok", tiktok: &tikTokDiscovery{advertiser: "123", country: "US"}},
		"weibo":       {URL: upstream.URL + "/weibo", dataX: &dataXBoard{platform: "weibo", board: "hot_search", maxPrice: "0.002"}},
		"xiaohongshu": {URL: upstream.URL + "/xiaohongshu", dataX: &dataXBoard{platform: "xiaohongshu", board: "inspiration", maxPrice: "0.020"}},
		"reels":       {URL: upstream.URL + "/reels", reels: true},
	}}
	if err := collector.Collect(ctx, now); err != nil {
		t.Fatal(err)
	}
	api := httptest.NewServer(Handler(store))
	defer api.Close()
	res, err := http.Get(api.URL + "/api/snapshots?date=" + day)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var board BoardResponse
	if err := json.NewDecoder(res.Body).Decode(&board); err != nil || res.StatusCode != 200 || len(board.Snapshots) != 4 {
		t.Fatalf("API did not publish all four snapshots: %+v %v", board, err)
	}
	expected := map[string]string{"tiktok": "#winter", "weibo": "冬日市集", "xiaohongshu": "居家灵感", "reels": "周末 公园"}
	for _, snapshot := range board.Snapshots {
		if snapshot.Sample || len(snapshot.Topics) != 2 || snapshot.Topics[0].Rank != 1 ||
			snapshot.Topics[0].Title != expected[snapshot.Platform] || snapshot.Topics[1].Rank != 2 {
			t.Fatalf("invalid snapshot: %+v", snapshot)
		}
	}
}

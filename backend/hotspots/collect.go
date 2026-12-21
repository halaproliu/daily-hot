package hotspots

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var beijing = time.FixedZone("Beijing", 8*60*60)

const feedLimit = 1 << 20
const retryInterval = 15 * time.Minute

type Feed struct {
	URL    string
	Token  string
	region string
	douyin *douyinAuth
	tiktok *tikTokDiscovery
	dataX  *dataXBoard
	reels  bool
}

type Collector struct {
	Store  Store
	Feeds  map[string]Feed
	Client *http.Client
}

func ConfiguredFeeds(env func(string) string) (map[string]Feed, error) {
	feeds := make(map[string]Feed)
	for _, platform := range Platforms {
		name := "HOTSPOTS_" + strings.ToUpper(platform.ID)
		raw := strings.TrimSpace(env(name + "_URL"))
		if raw == "" {
			continue
		}
		endpoint, err := url.Parse(raw)
		if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.Fragment != "" ||
			(endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && localHost(endpoint.Hostname()))) {
			return nil, fmt.Errorf("%s_URL must be HTTPS or local HTTP", name)
		}
		feeds[platform.ID] = Feed{URL: raw, Token: env(name + "_TOKEN")}
	}
	if err := configureOfficialFeeds(feeds, env); err != nil {
		return nil, err
	}
	if err := configureAdditionalFeeds(feeds, env); err != nil {
		return nil, err
	}
	return feeds, nil
}

func ConfiguredFeed(env func(string) string, platform string) (map[string]Feed, error) {
	if !knownPlatform(platform) {
		return nil, fmt.Errorf("unknown platform %q", platform)
	}
	prefix := "HOTSPOTS_" + strings.ToUpper(platform) + "_"
	feeds, err := ConfiguredFeeds(func(name string) string {
		if strings.HasPrefix(name, prefix) {
			return env(name)
		}
		return ""
	})
	if err == nil && len(feeds) == 0 {
		return nil, fmt.Errorf("no hotspot feed configured for %s", platform)
	}
	return feeds, err
}

func localHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func FeedClient() *http.Client {
	return &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func (c Collector) Collect(ctx context.Context, now time.Time) error {
	if len(c.Feeds) == 0 {
		return errors.New("no hotspot feeds configured")
	}
	local := now.In(beijing)
	date := local.Format(DateLayout)
	today, err := c.Store.Snapshots(ctx, date)
	if err != nil {
		return err
	}
	yesterday, err := c.Store.Snapshots(ctx, local.AddDate(0, 0, -1).Format(DateLayout))
	if err != nil {
		return err
	}
	completed := make(map[string]bool)
	previousRanks := make(map[string]map[string]int)
	for _, snapshot := range today {
		completed[snapshot.Platform] = !snapshot.Sample
	}
	for _, snapshot := range yesterday {
		if snapshot.Sample {
			continue
		}
		ranks := make(map[string]int, len(snapshot.Topics))
		for _, topic := range snapshot.Topics {
			ranks[topic.ID] = topic.Rank
		}
		previousRanks[snapshot.Platform] = ranks
	}
	var failures []error
	for _, platform := range Platforms {
		feed, enabled := c.Feeds[platform.ID]
		if !enabled || completed[platform.ID] {
			continue
		}
		topics, err := fetchTopics(ctx, c.Client, feed, date)
		if err == nil {
			for i := range topics {
				topics[i].Rank = i + 1
				topics[i].Change = 0
				if previous, found := previousRanks[platform.ID][topics[i].ID]; found {
					topics[i].Change = previous - topics[i].Rank
				}
			}
			err = c.Store.Save(ctx, Snapshot{Date: date, Platform: platform.ID, UpdatedAt: now, Topics: topics})
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", platform.ID, err))
		}
	}
	return errors.Join(failures...)
}

func fetchTopics(ctx context.Context, client *http.Client, feed Feed, day string) ([]Topic, error) {
	if feed.region != "" {
		return fetchGoogleRSS(ctx, client, feed)
	}
	if feed.douyin != nil {
		return fetchDouyin(ctx, client, feed)
	}
	if feed.tiktok != nil {
		return fetchTikTokTrends(ctx, client, feed)
	}
	if feed.dataX != nil {
		return fetchDataXTrends(ctx, client, feed, day)
	}
	if feed.reels {
		return fetchRecentReels(ctx, client, feed)
	}
	endpoint, err := url.Parse(feed.URL)
	if err != nil {
		return nil, errors.New("invalid feed URL")
	}
	query := endpoint.Query()
	query.Set("date", day)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, errors.New("invalid feed request")
	}
	req.Header.Set("Accept", "application/json")
	if feed.Token != "" {
		req.Header.Set("Authorization", "Bearer "+feed.Token)
	}
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Date   string  `json:"date"`
		Topics []Topic `json:"topics"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Date != day {
		return nil, errors.New("feed must contain a valid payload for the requested date")
	}
	if len(payload.Topics) == 0 || len(payload.Topics) > maxTopics {
		return nil, errors.New("feed must contain 1 to 100 topics")
	}
	return payload.Topics, nil
}

func readFeed(client *http.Client, req *http.Request) ([]byte, error) {
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("feed request failed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed returned HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, feedLimit+1))
	if err != nil || len(body) > feedLimit {
		return nil, errors.New("unreadable or oversized feed")
	}
	return body, nil
}

func scheduledAt(now time.Time) time.Time {
	local := now.In(beijing)
	return time.Date(local.Year(), local.Month(), local.Day(), 8, 0, 0, 0, beijing)
}

func retryAt(now time.Time, failed bool) time.Time {
	schedule := scheduledAt(now)
	if now.Before(schedule) {
		return schedule
	}
	tomorrow := schedule.AddDate(0, 0, 1)
	if failed {
		retry := now.Add(retryInterval)
		if retry.In(beijing).Day() == now.In(beijing).Day() {
			return retry
		}
	}
	return tomorrow
}

func (c Collector) Run(ctx context.Context) error {
	if len(c.Feeds) == 0 {
		return errors.New("no hotspot feeds configured")
	}
	for ctx.Err() == nil {
		now := time.Now()
		var err error
		if !now.Before(scheduledAt(now)) {
			err = c.Collect(ctx, now)
			if err != nil {
				slog.Warn("collection incomplete", "error", err)
			}
		}
		next := retryAt(now, err != nil)
		timer := time.NewTimer(time.Until(next))
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
	return nil
}

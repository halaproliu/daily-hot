package hotspots

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const tikTokTrendsURL = "https://business-api.tiktok.com/open_api/v1.3/discovery/trending_list/"
const dataXBaseURL = "https://api.dataxapi.com/v1/"
const recentReelsURL = "https://api.scrapecreators.com/v1/instagram/reels/trending"

var usdAmount = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]{1,6})?$`)
var decimalID = regexp.MustCompile(`^[0-9]+$`)

type tikTokDiscovery struct {
	advertiser string
	country    string
}

type dataXBoard struct {
	platform string
	board    string
	maxPrice string
}

func countryCode(region string) bool {
	return len(region) == 2 && region[0] >= 'A' && region[0] <= 'Z' && region[1] >= 'A' && region[1] <= 'Z'
}

func configureAdditionalFeeds(feeds map[string]Feed, env func(string) string) error {
	advertiser := strings.TrimSpace(env("HOTSPOTS_TIKTOK_ADVERTISER_ID"))
	token := strings.TrimSpace(env("HOTSPOTS_TIKTOK_ACCESS_TOKEN"))
	if advertiser != "" || token != "" {
		if _, exists := feeds["tiktok"]; exists {
			return errors.New("set either TikTok Business credentials or HOTSPOTS_TIKTOK_URL")
		}
		if !decimalID.MatchString(advertiser) || token == "" {
			return errors.New("TikTok Business requires a numeric advertiser ID and an access token")
		}
		country := strings.ToUpper(strings.TrimSpace(env("HOTSPOTS_TIKTOK_REGION")))
		if country == "" {
			country = "US"
		}
		if !countryCode(country) {
			return errors.New("HOTSPOTS_TIKTOK_REGION must be a two-letter country code")
		}
		feeds["tiktok"] = Feed{
			URL: tikTokTrendsURL, Token: token, tiktok: &tikTokDiscovery{advertiser: advertiser, country: country},
		}
	}

	for _, options := range []struct{ platform, board string }{
		{"xiaohongshu", "inspiration"}, {"weibo", "hot_search"},
	} {
		prefix := "HOTSPOTS_" + strings.ToUpper(options.platform) + "_DATAXAPI_"
		key := strings.TrimSpace(env(prefix + "KEY"))
		maxPrice := strings.TrimSpace(env(prefix + "MAX_PRICE"))
		if key == "" && maxPrice == "" {
			continue
		}
		if _, exists := feeds[options.platform]; exists {
			return fmt.Errorf("set either %s DataXAPI settings or its JSON feed URL", options.platform)
		}
		if key == "" || !usdAmount.MatchString(maxPrice) {
			return fmt.Errorf("%sKEY and %sMAX_PRICE in USD are required", prefix, prefix)
		}
		feeds[options.platform] = Feed{
			URL: dataXBaseURL + options.platform + "/trends/list", Token: key,
			dataX: &dataXBoard{platform: options.platform, board: options.board, maxPrice: maxPrice},
		}
	}
	if key := strings.TrimSpace(env("HOTSPOTS_REELS_SCRAPECREATORS_KEY")); key != "" {
		if _, exists := feeds["reels"]; exists {
			return errors.New("set either HOTSPOTS_REELS_SCRAPECREATORS_KEY or HOTSPOTS_REELS_URL")
		}
		feeds["reels"] = Feed{URL: recentReelsURL, Token: key, reels: true}
	}
	return nil
}

func fetchRecentReels(ctx context.Context, client *http.Client, feed Feed) ([]Topic, error) {
	req, err := rankedFeedRequest(ctx, feed.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", feed.Token)
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	var response struct {
		Success bool `json:"success"`
		Reels   []struct {
			ID        string `json:"id"`
			Shortcode string `json:"shortcode"`
			Caption   string `json:"caption"`
			PlayCount *int64 `json:"play_count"`
		} `json:"reels"`
	}
	if err := json.Unmarshal(body, &response); err != nil || !response.Success {
		return nil, errors.New("recent Reels request was rejected")
	}
	rows := make([]rankedTopic, 0, len(response.Reels))
	for i, reel := range response.Reels {
		id := reel.ID
		if id == "" {
			id = reel.Shortcode
		}
		if id == "" {
			continue
		}
		title := strings.Join(strings.Fields(reel.Caption), " ")
		if title == "" {
			title = "Reel · " + id
		}
		chars := []rune(title)
		if len(chars) > 160 {
			title = string(chars[:159]) + "…"
		}
		rows = append(rows, rankedTopic{rank: int64(i + 1), topic: Topic{
			ID: id, Title: title, Value: countText(reel.PlayCount),
		}})
	}
	return orderedTopics(rows)
}

func fetchTikTokTrends(ctx context.Context, client *http.Client, feed Feed) ([]Topic, error) {
	config := feed.tiktok
	req, err := rankedFeedRequest(ctx, feed.URL, url.Values{
		"advertiser_id": {config.advertiser}, "country_code": {config.country},
		"date_range": {"1DAY"}, "category_name": {"ALL"}, "discovery_type": {"HASHTAG"},
	})
	if err != nil {
		return nil, err
	}
	req.Header.Set("Access-Token", feed.Token)
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	var response struct {
		Code json.Number `json:"code"`
		Data struct {
			List []struct {
				ID    string      `json:"hashtag_id"`
				Name  string      `json:"hashtag_name"`
				Rank  json.Number `json:"rank_position"`
				Views *int64      `json:"views"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &response); err != nil || response.Code != "0" {
		return nil, errors.New("TikTok Business trending list request was rejected")
	}
	rows := make([]rankedTopic, 0, len(response.Data.List))
	for _, item := range response.Data.List {
		rank, _ := item.Rank.Int64()
		name := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(item.Name), "#"))
		if item.ID == "" || name == "" || rank < 1 {
			continue
		}
		rows = append(rows, rankedTopic{rank: rank, topic: Topic{
			ID: config.country + ":" + item.ID, Title: "#" + name, Value: countText(item.Views),
		}})
	}
	return orderedTopics(rows)
}

func fetchDataXTrends(ctx context.Context, client *http.Client, feed Feed, day string) ([]Topic, error) {
	config := feed.dataX
	req, err := rankedFeedRequest(ctx, feed.URL, url.Values{"board": {config.board}})
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+feed.Token)
	req.Header.Set("X-Max-Price", config.maxPrice)
	req.Header.Set("Idempotency-Key", "relang-"+config.platform+"-"+config.board+"-"+day)
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	var response struct {
		Code string `json:"code"`
		Data struct {
			Items []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Rank *int64 `json:"rank"`
				Heat *int64 `json:"heat"`
			} `json:"items"`
		} `json:"data"`
		Meta struct {
			Status    string    `json:"result_status"`
			FetchedAt time.Time `json:"fetched_at"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(body, &response); err != nil || response.Code != "ok" {
		return nil, errors.New("DataXAPI trends request was rejected")
	}
	if response.Meta.FetchedAt.In(beijing).Format(DateLayout) != day {
		return nil, errors.New("DataXAPI snapshot is not from the requested Beijing date")
	}
	if response.Meta.Status != "complete" && response.Meta.Status != "partial" {
		return nil, errors.New("DataXAPI trends contains no usable results")
	}

	rows := make([]rankedTopic, 0, len(response.Data.Items))
	for i, item := range response.Data.Items {
		title := strings.TrimSpace(item.Name)
		if title == "" {
			continue
		}
		rank := int64(i + 1)
		if config.platform == "weibo" {
			if item.Rank == nil || *item.Rank < 1 {
				continue
			}
			rank = *item.Rank
		}
		id := item.ID
		if id == "" {
			id = titleID(config.platform, title)
		}
		rows = append(rows, rankedTopic{rank: rank, topic: Topic{ID: id, Title: title, Value: countText(item.Heat)}})
	}
	return orderedTopics(rows)
}

func rankedFeedRequest(ctx context.Context, rawURL string, params url.Values) (*http.Request, error) {
	endpoint, err := url.Parse(rawURL)
	if err != nil {
		return nil, errors.New("invalid trend endpoint URL")
	}
	query := endpoint.Query()
	for name, values := range params {
		query[name] = values
	}
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, errors.New("invalid trend request")
	}
	req.Header.Set("Accept", "application/json")
	return req, nil
}

type rankedTopic struct {
	rank  int64
	topic Topic
}

func orderedTopics(rows []rankedTopic) ([]Topic, error) {
	if len(rows) == 0 {
		return nil, errors.New("trend response contains no ranked topics")
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].rank < rows[j].rank })
	topics := make([]Topic, 0, min(len(rows), maxTopics))
	seen := make(map[string]bool)
	for _, row := range rows {
		if seen[row.topic.ID] {
			continue
		}
		seen[row.topic.ID] = true
		topics = append(topics, row.topic)
		if len(topics) == maxTopics {
			break
		}
	}
	return topics, nil
}

func countText(count *int64) string {
	if count == nil || *count < 0 {
		return "—"
	}
	return fmt.Sprint(*count)
}

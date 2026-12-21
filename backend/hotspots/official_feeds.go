package hotspots

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	googleRSSURL   = "https://trends.google.com/trending/rss"
	douyinHotURL   = "https://open.douyin.com/hotsearch/sentences/"
	douyinTokenURL = "https://open.douyin.com/oauth/client_token/"
)

func configureOfficialFeeds(feeds map[string]Feed, env func(string) string) error {
	region := strings.ToUpper(strings.TrimSpace(env("HOTSPOTS_GOOGLE_REGION")))
	if region != "" {
		if _, exists := feeds["google"]; exists {
			return errors.New("set either HOTSPOTS_GOOGLE_REGION or HOTSPOTS_GOOGLE_URL")
		}
		if !countryCode(region) {
			return errors.New("HOTSPOTS_GOOGLE_REGION must be a two-letter country code")
		}
		feeds["google"] = Feed{URL: googleRSSURL, region: region}
	}
	key := strings.TrimSpace(env("HOTSPOTS_DOUYIN_CLIENT_KEY"))
	secret := strings.TrimSpace(env("HOTSPOTS_DOUYIN_CLIENT_SECRET"))
	if key == "" && secret == "" {
		return nil
	}
	if _, exists := feeds["douyin"]; exists {
		return errors.New("set either the Douyin app credentials or HOTSPOTS_DOUYIN_URL")
	}
	if key == "" || secret == "" {
		return errors.New("both Douyin client key and client secret are required")
	}
	feeds["douyin"] = Feed{
		URL:    douyinHotURL,
		douyin: &douyinAuth{key: key, secret: secret, tokenURL: douyinTokenURL},
	}
	return nil
}

func fetchGoogleRSS(ctx context.Context, client *http.Client, feed Feed) ([]Topic, error) {
	endpoint, err := url.Parse(feed.URL)
	if err != nil {
		return nil, errors.New("invalid Google RSS URL")
	}
	query := endpoint.Query()
	query.Set("geo", feed.region)
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, errors.New("invalid Google RSS request")
	}
	req.Header.Set("Accept", "application/rss+xml, application/xml")
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	return parseGoogleRSS(body, feed.region)
}

func parseGoogleRSS(body []byte, region string) ([]Topic, error) {
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Items   []struct {
			Title   string `xml:"title"`
			Traffic string `xml:"https://trends.google.com/trending/rss approx_traffic"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(body, &rss); err != nil {
		return nil, errors.New("invalid Google Trends RSS response")
	}
	topics := make([]Topic, 0, min(len(rss.Items), maxTopics))
	seen := make(map[string]bool)
	for _, item := range rss.Items {
		title := strings.TrimSpace(item.Title)
		id := titleID(region, title)
		if title == "" || seen[id] {
			continue
		}
		traffic := strings.TrimSpace(item.Traffic)
		if traffic == "" {
			traffic = "—"
		}
		seen[id] = true
		topics = append(topics, Topic{ID: id, Title: title, Value: traffic})
		if len(topics) == maxTopics {
			break
		}
	}
	if len(topics) == 0 {
		return nil, errors.New("Google Trends RSS contains no topics")
	}
	return topics, nil
}

type douyinAuth struct {
	key, secret, tokenURL string
	mu                    sync.Mutex
	token                 string
	expiresAt             time.Time
}

func (auth *douyinAuth) accessToken(ctx context.Context, client *http.Client) (string, error) {
	auth.mu.Lock()
	defer auth.mu.Unlock()
	now := time.Now()
	if auth.token != "" && now.Add(time.Minute).Before(auth.expiresAt) {
		return auth.token, nil
	}
	var data bytes.Buffer
	form := multipart.NewWriter(&data)
	for field, value := range map[string]string{
		"grant_type": "client_credential", "client_key": auth.key, "client_secret": auth.secret,
	} {
		if err := form.WriteField(field, value); err != nil {
			return "", err
		}
	}
	if err := form.Close(); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, auth.tokenURL, &data)
	if err != nil {
		return "", errors.New("invalid Douyin token request")
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	body, err := readFeed(client, req)
	if err != nil {
		return "", fmt.Errorf("Douyin token: %w", err)
	}
	var result struct {
		Data struct {
			Code    json.Number `json:"error_code"`
			Token   string      `json:"access_token"`
			Seconds json.Number `json:"expires_in"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Data.Code != "0" || result.Data.Token == "" {
		return "", errors.New("Douyin token request was rejected")
	}
	seconds, err := result.Data.Seconds.Int64()
	if err != nil || seconds <= 0 {
		return "", errors.New("invalid Douyin token expiry")
	}
	auth.token = result.Data.Token
	auth.expiresAt = now.Add(time.Duration(seconds) * time.Second)
	return auth.token, nil
}

func fetchDouyin(ctx context.Context, client *http.Client, feed Feed) ([]Topic, error) {
	token, err := feed.douyin.accessToken(ctx, client)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed.URL, nil)
	if err != nil {
		return nil, errors.New("invalid Douyin hot words request")
	}
	req.Header.Set("access-token", token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	body, err := readFeed(client, req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Data struct {
			Code json.Number `json:"error_code"`
			List []struct {
				Title string `json:"sentence"`
				Heat  *int64 `json:"hot_level"`
			} `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil || result.Data.Code != "0" {
		return nil, errors.New("Douyin hot words request was rejected")
	}
	topics := make([]Topic, 0, min(len(result.Data.List), maxTopics))
	seen := make(map[string]bool)
	for _, item := range result.Data.List {
		title := strings.TrimSpace(item.Title)
		id := titleID("douyin", title)
		if title == "" || seen[id] {
			continue
		}
		value := "—"
		if item.Heat != nil {
			value = strconv.FormatInt(*item.Heat, 10)
		}
		seen[id] = true
		topics = append(topics, Topic{ID: id, Title: title, Value: value})
		if len(topics) == maxTopics {
			break
		}
	}
	if len(topics) == 0 {
		return nil, errors.New("Douyin hot words response contains no topics")
	}
	return topics, nil
}

func titleID(namespace, title string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(title), " "))
	return fmt.Sprintf("%x", sha256.Sum256([]byte(namespace+"\x00"+normalized)))
}

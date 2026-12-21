package hotspots

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const DateLayout = "2006-01-02"
const maxTopics = 100

type Platform struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Short  string `json:"short,omitempty"`
	Sub    string `json:"sub"`
	Metric string `json:"metric"`
}

var Platforms = []Platform{
	{"douyin", "抖音", "", "热榜", "热度"},
	{"google", "Google Trends", "Google", "搜索趋势", "搜索量"},
	{"tiktok", "TikTok", "", "热门话题", "播放量"},
	{"xiaohongshu", "小红书", "", "热门笔记话题", "热度"},
	{"weibo", "微博", "", "热搜榜", "热度"},
	{"reels", "Instagram Reels", "Reels", "热门短视频", "播放量"},
}

type Topic struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Value  string `json:"value"`
	Rank   int    `json:"rank"`
	Change int    `json:"change"`
}

type Snapshot struct {
	Date      string    `json:"date"`
	Platform  string    `json:"platform"`
	UpdatedAt time.Time `json:"updatedAt"`
	Sample    bool      `json:"sample"`
	Topics    []Topic   `json:"topics"`
}

func ValidDate(value string) bool {
	date, err := time.Parse(DateLayout, value)
	return err == nil && date.Year() >= 1000 && date.Format(DateLayout) == value
}

func knownPlatform(id string) bool {
	for _, platform := range Platforms {
		if platform.ID == id {
			return true
		}
	}
	return false
}

func (s Snapshot) Validate() error {
	if !ValidDate(s.Date) || !knownPlatform(s.Platform) || s.UpdatedAt.IsZero() {
		return errors.New("snapshot needs a valid date, platform, and update time")
	}
	if len(s.Topics) == 0 || len(s.Topics) > maxTopics {
		return errors.New("snapshot needs 1 to 100 topics")
	}
	seen := make(map[string]bool, len(s.Topics))
	for i, topic := range s.Topics {
		if !validText(topic.ID, 128) || seen[topic.ID] || !validText(topic.Title, 300) ||
			!validText(topic.Value, 64) || topic.Rank != i+1 || topic.Change < -100 || topic.Change > 100 {
			return fmt.Errorf("invalid or duplicate topic at rank %d", i+1)
		}
		seen[topic.ID] = true
	}
	return nil
}

func validText(value string, max int) bool {
	return utf8.ValidString(value) && strings.TrimSpace(value) != "" && utf8.RuneCountInString(value) <= max
}

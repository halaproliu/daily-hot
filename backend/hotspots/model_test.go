package hotspots

import (
	"testing"
	"time"
)

func testSnapshot(date string) Snapshot {
	return Snapshot{
		Date: date, Platform: "douyin", UpdatedAt: time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC), Sample: true,
		Topics: []Topic{{ID: "first", Title: "冬日榜单", Value: "912万", Rank: 1}, {ID: "second", Title: "冬日饮品", Value: "231万", Rank: 2}},
	}
}

func TestSnapshotValidation(t *testing.T) {
	for _, test := range []struct {
		name string
		edit func(*Snapshot)
	}{
		{"invalid date", func(s *Snapshot) { s.Date = "2026-02-30" }},
		{"unknown platform", func(s *Snapshot) { s.Platform = "invalid" }},
		{"empty timestamp", func(s *Snapshot) { s.UpdatedAt = time.Time{} }},
		{"empty topics", func(s *Snapshot) { s.Topics = nil }},
		{"duplicate", func(s *Snapshot) { s.Topics[1].ID = s.Topics[0].ID }},
		{"invalid rank", func(s *Snapshot) { s.Topics[1].Rank = 1 }},
		{"empty title", func(s *Snapshot) { s.Topics[0].Title = " " }},
	} {
		t.Run(test.name, func(t *testing.T) {
			s := testSnapshot("2026-12-19")
			test.edit(&s)
			if err := s.Validate(); err == nil {
				t.Fatal("invalid snapshot accepted")
			}
		})
	}
	if err := testSnapshot("2026-12-19").Validate(); err != nil {
		t.Fatal(err)
	}
}

package hotspots

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type testReader struct {
	dates []string
	err   error
}

func (r testReader) Dates(context.Context) ([]string, error) { return r.dates, r.err }
func (r testReader) Snapshots(_ context.Context, date string) ([]Snapshot, error) {
	if len(r.dates) > 0 && r.dates[0] == date {
		return []Snapshot{testSnapshot(date)}, nil
	}
	return []Snapshot{}, nil
}

func TestSnapshotHTTP(t *testing.T) {
	for _, test := range []struct {
		query  string
		reader testReader
		status int
		date   string
	}{
		{"", testReader{dates: []string{"2026-12-19"}}, 200, "2026-12-19"},
		{"", testReader{dates: []string{}}, 200, ""},
		{"?date=2026-12-01", testReader{dates: []string{}}, 404, ""},
		{"?date=2026-15-01", testReader{}, 400, ""},
		{"", testReader{err: errors.New("offline")}, 503, ""},
	} {
		result := httptest.NewRecorder()
		Handler(test.reader).ServeHTTP(result, httptest.NewRequest("GET", "/api/snapshots"+test.query, nil))
		if result.Code != test.status || result.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%q: got %d, want %d", test.query, result.Code, test.status)
		}
		if test.status == 200 {
			var body BoardResponse
			if err := json.Unmarshal(result.Body.Bytes(), &body); err != nil || body.Date != test.date || len(body.Platforms) != 6 {
				t.Fatalf("unexpected response: %+v %v", body, err)
			}
		}
	}
}

func TestHTTPMySQLE2E(t *testing.T) {
	store := mysqlTestStore(t)
	snapshot := testSnapshot("2092-01-02")
	if err := store.Save(context.Background(), snapshot); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(Handler(store))
	defer server.Close()
	res, err := http.Get(server.URL + "/api/snapshots?date=" + snapshot.Date)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var body BoardResponse
	err = json.NewDecoder(res.Body).Decode(&body)
	if err != nil || res.StatusCode != 200 || body.Date != snapshot.Date || len(body.Snapshots) != 1 || !body.Snapshots[0].Sample || body.Snapshots[0].Topics[0].Title != snapshot.Topics[0].Title {
		t.Fatalf("unexpected mysql HTTP response: %+v %v", body, err)
	}
}

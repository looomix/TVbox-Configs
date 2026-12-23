package probe

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestExtractLinksAndPickMediaLink(t *testing.T) {
	raw := "第1集$https://cdn.example.com/a.m3u8#第2集$https://cdn.example.com/b.mp4$$$" +
		"线路$https://web.example.com/player?id=1"
	links := extractLinks(raw)
	if len(links) != 3 {
		t.Fatalf("want 3 links, got %v", links)
	}
	if got := pickMediaLink(links); got != "https://cdn.example.com/a.m3u8" {
		t.Fatalf("direct media link must be preferred over player page, got %q", got)
	}
}

func TestDeriveTagsAndFingerprint(t *testing.T) {
	list := []item{
		{Name: "4K 动漫影片 A", TypeName: "蓝光动漫"},
		{Name: "综艺大赏 B", TypeName: "综艺"},
		{Name: "短剧 C", TypeName: "短剧"},
		{Name: "Should Be Ignored D", TypeName: "体育"},
	}
	want := []string{"4K", "动漫", "综艺", "短剧", "体育"}
	if got := deriveTags(list); !reflect.DeepEqual(got, want) {
		t.Fatalf("deriveTags = %v, want %v", got, want)
	}
	fp1 := fingerprintItems(list)
	fp2 := fingerprintItems([]item{
		{Name: "  4k   动漫影片 a "},
		{Name: "综艺大赏 b"},
		{Name: "短剧 c"},
		{Name: "different fourth item"},
	})
	if fp1 == "" || fp1 != fp2 {
		t.Fatalf("fingerprint should normalize and only use the first three titles: %q vs %q", fp1, fp2)
	}
	if fp1 == fingerprintItems(list[:2]) {
		t.Fatalf("different title prefixes must not share a fingerprint")
	}
}

func TestVerifyPlaybackOK(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/api.php/provide/vod", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"list":[{"vod_name":"4K 测试影片","type_name":"4K动漫","vod_play_url":"第1集$%s/stream/1.m3u8"}]}`, srv.URL)
	})
	mux.HandleFunc("/stream/1.m3u8", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			t.Errorf("playback probe must send a Range header")
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		fmt.Fprint(w, "#EXTM3U\n#EXT-X-VERSION:3\n")
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	SetPlaybackCheck(true)
	defer SetPlaybackCheck(false)
	r := Verify(NewClient(3*time.Second), api(srv), time.Time{})
	if r.State != "ok" || !r.Playable || !r.PlayChecked || r.PlayURL == "" {
		t.Fatalf("playable HLS sample should verify, got %+v", r)
	}
	if len(r.Tags) == 0 {
		t.Fatalf("tags must be derived from the catalogue, got %+v", r)
	}
}

func TestVerifyPlaybackDeadDegradesToLimited(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/api.php/provide/vod", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"list":[{"vod_name":"测试影片","vod_play_url":"第1集$%s/stream/missing.mp4"}]}`, srv.URL)
	})
	mux.HandleFunc("/stream/missing.mp4", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	SetPlaybackCheck(true)
	defer SetPlaybackCheck(false)
	r := Verify(NewClient(3*time.Second), api(srv), time.Time{})
	if r.State != "limited" || r.Reason != ReasonPlayback {
		t.Fatalf("404 media sample must degrade to limited/playback_dead, got %+v", r)
	}
	if !r.PlayChecked || r.Playable {
		t.Fatalf("playback state should be recorded as checked and not playable, got %+v", r)
	}
}

func TestVerifyPlaybackForbiddenIsInconclusive(t *testing.T) {
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/api.php/provide/vod", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"list":[{"vod_name":"测试影片","vod_play_url":"第1集$%s/stream/private.mp4"}]}`, srv.URL)
	})
	mux.HandleFunc("/stream/private.mp4", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "forbidden", http.StatusForbidden)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	SetPlaybackCheck(true)
	defer SetPlaybackCheck(false)
	r := Verify(NewClient(3*time.Second), api(srv), time.Time{})
	if r.State != "ok" {
		t.Fatalf("403 is inconclusive and must not downgrade a valid catalogue, got %+v", r)
	}
	if r.PlayChecked || r.Playable {
		t.Fatalf("inconclusive playback must not claim checked/playable, got %+v", r)
	}
}

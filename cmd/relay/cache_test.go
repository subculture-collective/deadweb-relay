package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"deadweb-relay/internal/ratelimit"
)

func TestPublicConditionalReads(t *testing.T) {
	a := testAppWithTemplates(t)
	if _, err := a.store.PutNote("cache", "cache body", "text/plain"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.store.AddWall("visitor", "hello | world"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ target, accept string }{
		{"/notes/cache", "text/plain"}, {"/notes/cache?format=json", ""}, {"/notes/cache", "text/html"},
		{"/wall.txt", ""}, {"/wall.json", ""}, {"/wall/?after=999999999999999999", "text/html"},
	} {
		t.Run(tc.target+tc.accept, func(t *testing.T) {
			read := func(headers map[string]string) *httptest.ResponseRecorder {
				if headers == nil {
					headers = make(map[string]string)
				}
				headers["Accept"] = tc.accept
				return get(t, a, tc.target, headers)
			}
			first := read(nil)
			etag, modified := first.Header().Get("ETag"), first.Header().Get("Last-Modified")
			if !strings.HasPrefix(etag, `W/"`) || modified == "" {
				t.Fatalf("missing weak validator/date: %v", first.Header())
			}
			strong := strings.TrimPrefix(etag, "W/")
			for _, value := range []string{etag, strong, `"stale", ` + etag, etag + `, "stale"`, "*"} {
				w := read(map[string]string{"If-None-Match": value})
				if w.Code != 304 || w.Body.Len() != 0 || w.Header().Get("ETag") != etag {
					t.Errorf("%s => %d, headers %v, body %q", value, w.Code, w.Header(), w.Body.String())
				}
			}
			for _, date := range []string{modified, time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)} {
				if w := read(map[string]string{"If-Modified-Since": date}); w.Code != 304 {
					t.Errorf("date %s => %d", date, w.Code)
				}
			}
			for _, headers := range []map[string]string{
				{"If-None-Match": `"stale"`, "If-Modified-Since": modified},
				{"If-None-Match": `"prefix` + strings.Trim(strong, `"`) + `suffix"`},
				{"If-Modified-Since": "invalid"},
				{"If-Modified-Since": time.Unix(1, 0).UTC().Format(http.TimeFormat)},
			} {
				if w := read(headers); w.Code != 200 {
					t.Errorf("%v => %d", headers, w.Code)
				}
			}
			for _, encoding := range []string{"identity", "gzip"} {
				if w := read(map[string]string{"Accept-Encoding": encoding}); w.Header().Get("ETag") != etag {
					t.Errorf("encoding changed validator: %v", w.Header())
				}
			}
			r := httptest.NewRequest(http.MethodHead, tc.target, nil)
			r.Header.Set("Accept", tc.accept)
			r.Header.Set("If-None-Match", etag)
			w := httptest.NewRecorder()
			a.middleware(http.HandlerFunc(a.route)).ServeHTTP(w, r)
			if w.Code != 304 || w.Body.Len() != 0 {
				t.Fatalf("HEAD = %d %q", w.Code, w.Body.String())
			}
		})
	}
	if w := get(t, a, "/notes/missing", map[string]string{"If-None-Match": "*"}); w.Code != 404 {
		t.Fatalf("missing wildcard => %d", w.Code)
	}
	text := get(t, a, "/notes/cache", nil).Header().Get("ETag")
	if w := get(t, a, "/notes/cache?format=json", map[string]string{"If-None-Match": text}); w.Code != 200 {
		t.Fatal("text validator matched JSON")
	}
}

func TestIfNoneMatchGrammar(t *testing.T) {
	for _, tc := range []struct {
		value, etag string
		want        bool
	}{
		{`W/"a,b", "stale"`, `"a,b"`, true},
		{`"stale", W/"a,b"`, `W/"a,b"`, true},
		{`, , W/"current",`, `"current"`, true},
		{`"current"junk`, `"current"`, false},
		{`W/"unterminated`, `"current"`, false},
		{`"current" "other"`, `"current"`, false},
		{"", `"current"`, false},
	} {
		if got := ifNoneMatch(tc.value, tc.etag); got != tc.want {
			t.Errorf("%q vs %q = %t", tc.value, tc.etag, got)
		}
	}
}

func TestWriteRateLimitIncludesGETAndPUT(t *testing.T) {
	a := testAppWithTemplates(t)
	a.writeLimiter = ratelimit.New(2, time.Hour)
	for _, tc := range []struct{ target, outcome string }{
		{"/notes/rate?set=first", "note/"}, {"/notes/rate?set=first", "unchanged"},
		{"/wall.txt?post=second", "wall/"}, {"/wall.txt?post=second", "duplicate wall/"},
		{"/wall.txt?post=third", "rate-limited"},
	} {
		w := get(t, a, tc.target, nil)
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("X-Write"), tc.outcome) {
			t.Fatalf("%s = %d %v", tc.target, w.Code, w.Header())
		}
	}
	if w := get(t, a, "/notes/rate?append=third", nil); w.Code != 429 {
		t.Fatalf("GET rate limit = %d", w.Code)
	}
	w := httptest.NewRecorder()
	a.middleware(http.HandlerFunc(a.route)).ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/notes/rate", strings.NewReader("third")))
	if w.Code != 429 {
		t.Fatalf("PUT rate limit = %d", w.Code)
	}
	if v, _ := a.store.Note("rate"); v.Body != "first" || len(a.store.Wall()) != 1 {
		t.Fatal("rate-limited write changed stored content")
	}
}

func TestPutReportsWriteAndValidator(t *testing.T) {
	a := testAppWithTemplates(t)
	w := httptest.NewRecorder()
	a.middleware(http.HandlerFunc(a.route)).ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/notes/put", strings.NewReader("put body\n")))
	v, ok := a.store.Note("put")
	if !ok || w.Code != 200 || w.Header().Get("X-Write") != fmt.Sprintf("note/put v%d", v.Version) || w.Header().Get("X-Write-Note") == "" {
		t.Fatalf("PUT outcome: %d %v", w.Code, w.Header())
	}
	read := get(t, a, "/notes/put?format=json", nil)
	if w.Header().Get("ETag") == "" || w.Header().Get("ETag") != read.Header().Get("ETag") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("PUT validators/cache: %v", w.Header())
	}
}

func TestWriteURLsDoNotReturnNotModified(t *testing.T) {
	a := testAppWithTemplates(t)
	for _, target := range []string{"/notes/write?set=hello", "/notes/write?append=again", "/wall.txt?post=hello", "/wall.txt?post=hello"} {
		w := get(t, a, target, map[string]string{"If-None-Match": "*", "If-Modified-Since": time.Now().Add(time.Hour).UTC().Format(http.TimeFormat)})
		if w.Code != 200 || w.Header().Get("X-Write") == "" {
			t.Fatalf("write confirmation lost: %d %v", w.Code, w.Header())
		}
		for _, header := range []string{"X-Write", "X-Write-Note", "ETag", "Location"} {
			if !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), header) {
				t.Errorf("CORS does not expose %s", header)
			}
		}
	}
}

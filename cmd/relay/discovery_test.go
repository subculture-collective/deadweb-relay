package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiscoveryGuideIsReadableWithoutWriting(t *testing.T) {
	a := testAppWithTemplates(t)
	for _, path := range []string{"/", "/write-by-get.html", "/write-by-get.txt", "/llms.txt", "/help.txt", "/README.TXT", "/index.txt"} {
		w := get(t, a, path, nil)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "/write-by-get") {
			t.Errorf("%s: status %d, missing guide discovery", path, w.Code)
		}
		if strings.Contains(w.Body.String(), `href="/wall.txt?name=visitor&amp;post=`) {
			t.Errorf("%s has an actionable write example", path)
		}
	}
	if len(a.store.Wall()) != 0 || len(a.store.Guestbook()) != 0 || len(a.store.Notes("")) != 0 {
		t.Fatal("reading the guide created participant data")
	}
	guide := get(t, a, "/write-by-get.txt", nil).Body.String()
	for _, want := range []string{"https://relay.example.test/wall.txt?name=visitor&post=", "X-Write", "HEAD never writes", "Repeating append adds the line again", "A%2BB+%26+C"} {
		if !strings.Contains(guide, want) {
			t.Errorf("guide missing %q", want)
		}
	}
	llms := get(t, a, "/llms.txt", nil).Body.String()
	if !strings.HasPrefix(llms, "# ") || !strings.Contains(llms, "> A retro") || !strings.Contains(llms, "## Public collections") {
		t.Fatal("LLM map missing Markdown structure")
	}
	for _, path := range []string{"/llms.txt", "/write-by-get.txt", "/write-by-get.html"} {
		w := get(t, a, "/sitemap.xml", nil)
		if !strings.Contains(w.Body.String(), a.baseURL+path) {
			t.Errorf("sitemap missing %s", path)
		}
		post := httptest.NewRecorder()
		a.middleware(http.HandlerFunc(a.route)).ServeHTTP(post, httptest.NewRequest(http.MethodPost, path, nil))
		if post.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d", path, post.Code)
		}
	}
}

func TestMetadataUsesCleanCanonicalsAndPreservesPagination(t *testing.T) {
	a := testAppWithTemplates(t)
	for _, tc := range []struct{ path, canonical string }{
		{"/?utm_source=test", "/"},
		{"/guestbook/?page=2&format=html&utm_source=test", "/guestbook/?page=2"},
		{"/guestbook/?page=0", "/guestbook/"},
		{"/cgi-bin/guestbook.cgi", "/guestbook/"},
		{"/now", "/now.html"},
		{"/write-by-get.html", "/write-by-get.html"},
	} {
		w := get(t, a, tc.path, map[string]string{"Accept": "text/html"})
		want := `<link rel="canonical" href="` + a.baseURL + tc.canonical + `">`
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s lacks %s", tc.path, want)
		}
	}
	home := get(t, a, "/", nil).Body.String()
	wall := get(t, a, "/wall/", nil).Body.String()
	if !strings.Contains(home, `name="description" content="A retro homepage`) || !strings.Contains(wall, `name="description" content="A public text wall`) {
		t.Fatal("pages lack distinct descriptive metadata")
	}
	if strings.Contains(home, `name="robots" content="noindex`) {
		t.Fatal("homepage must stay indexable")
	}
	search := get(t, a, "/search?q=hello", nil)
	if search.Header().Get("X-Robots-Tag") != "noindex, follow" || !strings.Contains(search.Body.String(), `name="robots" content="noindex, follow"`) {
		t.Fatal("search result query missing noindex")
	}
}

func TestDocumentedGETWritesConfirmEncodedTextAndCannotBeCached(t *testing.T) {
	a := testAppWithTemplates(t)
	for _, tc := range []struct{ path, outcome string }{
		{"/wall.txt?name=visitor&post=A%2BB+%26+C", "wall/"},
		{"/guestbook/?name=visitor&body=A%2BB+%26+C&format=txt", "guestbook/"},
		{"/notes/visitors/unique?set=A%2BB+%26+C", "note/"},
	} {
		w := get(t, a, tc.path, nil)
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("X-Write"), tc.outcome) || !strings.Contains(w.Body.String(), "A+B & C") {
			t.Errorf("GET %s: status %d, outcome %q, body %q", tc.path, w.Code, w.Header().Get("X-Write"), w.Body.String())
		}
		if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Robots-Tag") != "noindex, follow" {
			t.Errorf("%s missing write response policy", tc.path)
		}
	}
	get(t, a, "/notes/visitors/unique?append=again", nil)
	get(t, a, "/notes/visitors/unique?append=again", nil)
	note, _ := a.store.Note("visitors/unique")
	if note.Body != "A+B & C\nagain\nagain" {
		t.Fatalf("append retry behavior = %q", note.Body)
	}
	head := httptest.NewRecorder()
	a.middleware(http.HandlerFunc(a.route)).ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/wall.txt?post=do+not+store", nil))
	if len(a.store.Wall()) != 1 || head.Header().Get("X-Write") != "" {
		t.Fatal("HEAD must not write")
	}
	html := get(t, a, "/wall/?post=html+check", nil).Body.String()
	if !strings.Contains(html, `<meta name="robots" content="noindex, follow">`) || !strings.Contains(html, `<link rel="canonical" href="`+a.baseURL+`/wall/">`) {
		t.Fatal("write URL metadata must point to read-only collection")
	}
}

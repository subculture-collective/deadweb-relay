package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func testAppWithTemplates(t *testing.T) *app {
	t.Helper()
	a := testApp(t)
	var err error
	if a.tHome, err = parseTemplate("home.html"); err != nil {
		t.Fatal(err)
	}
	if a.tList, err = parseTemplate("list.html"); err != nil {
		t.Fatal(err)
	}
	if a.tPlain, err = parseTemplate("plainpage.html"); err != nil {
		t.Fatal(err)
	}
	return a
}

func get(t *testing.T, a *app, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, target, nil)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.middleware(http.HandlerFunc(a.route)).ServeHTTP(w, r)
	return w
}

func TestHomeRendersCollageWithRecentActivity(t *testing.T) {
	a := testAppWithTemplates(t)
	if _, err := a.store.AddWall("webmaster", "hello wall"); err != nil {
		t.Fatal(err)
	}
	w := get(t, a, "/", nil)
	body := w.Body.String()
	if w.Code != http.StatusOK {
		t.Fatalf("home = %d", w.Code)
	}
	for _, want := range []string{`class="cols"`, "what's new", "hello wall", "hotlinewebring.club/subcult_tv-onnwee/next", "/cgi-bin/", "h-card", "/buttons.html"} {
		if !strings.Contains(body, want) {
			t.Errorf("home page missing %q", want)
		}
	}
	// Decoration is optional; the page and its native secrets are rendered by
	// the server. The local display driver restores settings before paint;
	// the remaining optional enhancements are deferred.
	haunt, _ := assetURL("haunt.js")
	display, _ := assetURL("display.js")
	if strings.Count(strings.ToLower(body), "<script") != 2 || !strings.Contains(body, `<script src="`+haunt+`" defer></script>`) || !strings.Contains(body, `<script src="`+display+`"></script>`) {
		t.Fatal("home must use only the two optional local enhancement scripts")
	}
	if !strings.Contains(body, `<link rel="stylesheet" href="/static/style.css?v=`) {
		t.Error("home stylesheet URL must carry a content version")
	}
	for _, want := range []string{`id="basement"`, `class="secret-files"`, `<details`, `href="/guestbook/"`} {
		if !strings.Contains(body, want) {
			t.Errorf("server-rendered content missing %q", want)
		}
	}
}

func TestAuthoredPagesServeAndListInSitemap(t *testing.T) {
	a := testAppWithTemplates(t)
	pages := map[string]string{
		"/links.html":    "neocities.org",
		"/links.txt":     "COOL LINKS",
		"/blogroll.opml": `<opml version="2.0">`,
		"/webring/":      "hotlinewebring.club/subcult_tv-onnwee/previous",
		"/buttons.html":  "/static/button.png",
		"/now.html":      "/now page",
		"/sitemap.html":  "whatsnew.html",
		"/sitemap.txt":   "https://relay.example.test/cgi-bin/",
		"/cgi-bin/":      "fortune.cgi",
		"/uptime.txt":    "started:",
		"/whatsnew.html": "what's new",
		"/recent.txt":    "",
	}
	for path, want := range pages {
		w := get(t, a, path, nil)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s = %d, missing %q", path, w.Code, want)
		}
	}
	sitemap := get(t, a, "/sitemap.xml", nil).Body.String()
	for _, p := range []string{"/whatsnew.html", "/now.html", "/links.html", "/webring/", "/buttons.html", "/cgi-bin/"} {
		if !strings.Contains(sitemap, "https://relay.example.test"+p) {
			t.Errorf("sitemap missing %s", p)
		}
	}
	for _, path := range []string{"/static/button.png", "/static/btn-site.svg", "/static/tile-checker.svg", "/static/divider-chain.svg"} {
		if w := get(t, a, path, nil); w.Code != http.StatusOK && w.Code != http.StatusNotFound {
			t.Errorf("%s = %d", path, w.Code)
		}
	}
}

func TestCGIUtilitiesAnswerInPlainTextAndStoreNothing(t *testing.T) {
	a := testAppWithTemplates(t)
	h := a.middleware(http.HandlerFunc(a.route))

	w := get(t, a, "/cgi-bin/sha256.cgi?q=abc", nil)
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("sha256 GET = %d %q", w.Code, w.Body.String())
	}
	raw := httptest.NewRequest(http.MethodPost, "/cgi-bin/sha256.cgi", strings.NewReader("abc"))
	raw.Header.Set("Content-Type", "text/plain")
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, raw)
	if strings.TrimSpace(rw.Body.String()) != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("sha256 raw POST = %q", rw.Body.String())
	}
	form := httptest.NewRequest(http.MethodPost, "/cgi-bin/wc.cgi", strings.NewReader(url.Values{"q": {"one two\nthree"}}.Encode()))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	fw := httptest.NewRecorder()
	h.ServeHTTP(fw, form)
	if !strings.Contains(fw.Body.String(), "lines: 2") || !strings.Contains(fw.Body.String(), "words: 3") {
		t.Fatalf("wc form POST = %q", fw.Body.String())
	}
	for _, path := range []string{"/cgi-bin/time.cgi", "/cgi-bin/uuid.cgi?n=3", "/cgi-bin/fortune.cgi", "/cgi-bin/env.cgi", "/cgi-bin/ip.cgi"} {
		w := get(t, a, path, map[string]string{"X-Probe": "yes"})
		if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
			t.Errorf("%s = %d %s", path, w.Code, w.Header().Get("Content-Type"))
		}
	}
	if w := get(t, a, "/cgi-bin/uuid.cgi?n=3", nil); strings.Count(w.Body.String(), "\n") != 3 {
		t.Fatalf("uuid count = %q", w.Body.String())
	}
	if w := get(t, a, "/cgi-bin/env.cgi", map[string]string{"X-Probe": "yes"}); !strings.Contains(w.Body.String(), "HTTP_X_PROBE=yes") {
		t.Fatalf("env.cgi = %q", w.Body.String())
	}
	if w := get(t, a, "/cgi-bin/nothing.cgi", nil); w.Code != http.StatusNotFound {
		t.Fatalf("unknown cgi = %d", w.Code)
	}
	if w := get(t, a, "/cgi-bin/guestbook.cgi?format=json", nil); w.Code != 200 {
		t.Fatalf("guestbook alias = %d", w.Code)
	}
	if len(a.store.Wall())+len(a.store.Guestbook())+len(a.store.Notes("")) != 0 {
		t.Fatal("cgi utilities must not write to the store")
	}
}

func TestGuestbookHomepageAndMoodFields(t *testing.T) {
	a := testAppWithTemplates(t)
	h := a.middleware(http.HandlerFunc(a.route))
	post := func(values url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/guestbook/", strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := post(url.Values{"name": {"v"}, "body": {"hi"}, "website": {"https://example.test/page"}, "mood": {";-)"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("valid post = %d %q", w.Code, w.Body.String())
	}
	if w := post(url.Values{"name": {"x"}, "body": {"hi"}, "website": {"javascript:alert(1)"}, "mood": {"<b>"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("post with junk fields = %d", w.Code)
	}
	entries := a.store.Guestbook()
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	if entries[0].Website != "" || entries[0].Mood != "" {
		t.Fatalf("junk fields stored: %+v", entries[0])
	}
	if entries[1].Website != "https://example.test/page" || entries[1].Mood != ";-)" {
		t.Fatalf("valid fields lost: %+v", entries[1])
	}
	page := get(t, a, "/guestbook/", map[string]string{"Accept": "text/html"}).Body.String()
	if !strings.Contains(page, `rel="nofollow ugc noopener"`) || !strings.Contains(page, ">example.test<") || !strings.Contains(page, `name="website"`) || !strings.Contains(page, `name="mood"`) {
		t.Fatalf("guestbook page missing homepage/mood rendering")
	}
	if strings.Contains(page, "javascript:") {
		t.Fatal("rejected website leaked into page")
	}
}

func TestNoteFoldersListAndConditionalGET(t *testing.T) {
	a := testAppWithTemplates(t)
	h := a.middleware(http.HandlerFunc(a.route))
	for _, p := range []string{"music/guitar/strings", "music/readme", "other"} {
		r := httptest.NewRequest(http.MethodPut, "/notes/"+p, strings.NewReader("body of "+p))
		r.Header.Set("Content-Type", "text/plain")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("PUT %s = %d", p, w.Code)
		}
	}
	text := get(t, a, "/notes/music/", nil)
	if text.Code != 200 || !strings.HasPrefix(text.Body.String(), "guitar/\n") || !strings.Contains(text.Body.String(), "readme\t") {
		t.Fatalf("folder text = %d %q", text.Code, text.Body.String())
	}
	html := get(t, a, "/notes/music/", map[string]string{"Accept": "text/html"})
	if !strings.Contains(html.Body.String(), `href="/notes/music/guitar/"`) || !strings.Contains(html.Body.String(), `href="/notes/music/readme"`) {
		t.Fatalf("folder html missing links: %q", html.Body.String())
	}
	js := get(t, a, "/notes/music/", map[string]string{"Accept": "application/json"})
	if !strings.Contains(js.Body.String(), `"dirs": [`) || !strings.Contains(js.Body.String(), `"guitar"`) {
		t.Fatalf("folder json = %q", js.Body.String())
	}
	if w := get(t, a, "/notes/nothing-here/", nil); w.Code != http.StatusNotFound {
		t.Fatalf("empty folder = %d", w.Code)
	}
	first := get(t, a, "/notes/other", nil)
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("note has no ETag")
	}
	if w := get(t, a, "/notes/other", map[string]string{"If-None-Match": etag}); w.Code != http.StatusNotModified {
		t.Fatalf("conditional GET = %d", w.Code)
	}
	if w := get(t, a, "/notes/other", map[string]string{"If-None-Match": `"note-1"`}); w.Code != 200 {
		t.Fatalf("stale conditional GET = %d", w.Code)
	}
}

func TestWallAcceptsJSONAndReadsAdvertiseCORS(t *testing.T) {
	a := testAppWithTemplates(t)
	h := a.middleware(http.HandlerFunc(a.route))
	r := httptest.NewRequest(http.MethodPost, "/wall/", strings.NewReader(`{"name":"j","body":"json wall"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"body": "json wall"`) {
		t.Fatalf("json wall post = %d %q", w.Code, w.Body.String())
	}
	read := get(t, a, "/wall.json", nil)
	if read.Header().Get("Access-Control-Allow-Origin") != "*" || read.Header().Get("Last-Modified") == "" {
		t.Fatalf("wall read headers = %v", read.Header())
	}
	if post := w.Header().Get("Access-Control-Allow-Origin"); post != "" {
		t.Fatalf("writes must not advertise CORS, got %q", post)
	}
}

func TestChatRoomShowsWallWithMetaRefresh(t *testing.T) {
	a := testAppWithTemplates(t)
	h := a.middleware(http.HandlerFunc(a.route))
	r := httptest.NewRequest(http.MethodPost, "/chat/", strings.NewReader(url.Values{"name": {"c"}, "body": {"hello room"}}.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/chat/" {
		t.Fatalf("chat post = %d %q", w.Code, w.Header().Get("Location"))
	}
	page := get(t, a, "/chat/", nil).Body.String()
	if !strings.Contains(page, `<meta http-equiv="refresh" content="45">`) || !strings.Contains(page, "hello room") {
		t.Fatalf("chat page missing refresh or message")
	}
	refresh, _ := assetURL("refresh.js")
	for _, want := range []string{`<noscript><meta http-equiv="refresh"`, `src="` + refresh + `" data-seconds="45"`, `class="chat-lines"`, `aria-label="Message"`} {
		if !strings.Contains(page, want) {
			t.Fatalf("chat page missing %q", want)
		}
	}
	if home := get(t, a, "/", nil).Body.String(); strings.Contains(home, "http-equiv=\"refresh\"") {
		t.Fatal("refresh must only appear on the chat page")
	}
	if len(a.store.Wall()) != 1 {
		t.Fatal("chat post should land on the wall")
	}
}

func TestWritesByLinkAreStoredOnceAndLogged(t *testing.T) {
	a := testAppWithTemplates(t)
	// wall: ?post= writes, repeat is deduplicated, plain read never writes
	first := get(t, a, "/wall/?name=fetcher&post=hello+from+a+link", nil)
	if first.Code != 200 || !strings.HasPrefix(first.Header().Get("X-Write"), "wall/") || !strings.Contains(first.Body.String(), "hello from a link") {
		t.Fatalf("wall GET write = %d %q", first.Code, first.Header().Get("X-Write"))
	}
	if _, err := a.store.AddWall("someone-else", "in between"); err != nil {
		t.Fatal(err)
	}
	again := get(t, a, "/wall.txt?name=fetcher&post=hello+from+a+link", nil)
	if !strings.HasPrefix(again.Header().Get("X-Write"), "duplicate") || len(a.store.Wall()) != 2 {
		t.Fatalf("duplicate wall GET stored again: %q, %d entries", again.Header().Get("X-Write"), len(a.store.Wall()))
	}
	if !strings.HasPrefix(again.Body.String(), "# already on the wall as #") {
		t.Fatalf("text body lacks confirmation line: %q", again.Body.String()[:60])
	}
	if !strings.Contains(first.Body.String(), "stored as wall #") || !strings.Contains(first.Body.String(), "by-link") {
		t.Fatal("html body lacks confirmation or by-link hint")
	}
	get(t, a, "/wall/?after=0", nil)
	if len(a.store.Wall()) != 2 {
		t.Fatal("plain wall read wrote something")
	}

	// guestbook: ?body= signs; the rendered page includes the entry and a Location
	gb := get(t, a, "/guestbook/?name=fetcher&body=signed+by+link&website=https://example.test/&mood=:-)", map[string]string{"Accept": "text/html"})
	if gb.Code != 200 || !strings.HasPrefix(gb.Header().Get("Location"), "/guestbook/") || !strings.Contains(gb.Body.String(), "signed by link") {
		t.Fatalf("guestbook GET write = %d %q", gb.Code, gb.Header().Get("X-Write"))
	}
	if e := a.store.Guestbook()[0]; e.Website != "https://example.test/" || e.Mood != ":-)" {
		t.Fatalf("guestbook GET fields lost: %+v", e)
	}
	get(t, a, "/guestbook/?name=fetcher&body=signed+by+link", nil)
	if len(a.store.Guestbook()) != 1 {
		t.Fatal("duplicate guestbook GET stored")
	}

	// notes: ?set= creates, ?append= adds a line, identical set is a no-op version-wise
	set := get(t, a, "/notes/board/today?set=first+line", nil)
	if set.Code != 200 || strings.TrimSpace(set.Body.String()) != "first line" {
		t.Fatalf("note set = %d %q", set.Code, set.Body.String())
	}
	v1, _ := a.store.Note("board/today")
	get(t, a, "/notes/board/today?set=first+line", nil)
	if v2, _ := a.store.Note("board/today"); v2.Version != v1.Version {
		t.Fatal("identical set created a new version")
	}
	app := get(t, a, "/notes/board/today?append=second+line", nil)
	if strings.TrimSpace(app.Body.String()) != "first line\nsecond line" {
		t.Fatalf("note append = %q", app.Body.String())
	}
	if w := get(t, a, "/notes/board/today?set=api_key%3Dabcdefghijklmnopqrstu", nil); w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("credential-like set = %d", w.Code)
	}

	// the event log must show these as GET writes
	events, err := a.store.EventTail(50)
	if err != nil {
		t.Fatal(err)
	}
	getWrites := 0
	for _, e := range events {
		if e.WriteType != "" && e.Method == http.MethodGet {
			getWrites++
		}
	}
	if getWrites != 4 {
		t.Fatalf("logged GET writes = %d, want 4", getWrites)
	}
}

func TestHomeFortuneAnotherStaysOnHomePage(t *testing.T) {
	a := testAppWithTemplates(t)
	body := get(t, a, "/?fortune=0", nil).Body.String()
	if !strings.Contains(body, `<p class="fortune-text">`+template.HTMLEscapeString(fortunes[0])+`</p>`) {
		t.Error("?fortune=0 must show the first quote inside the quote marks")
	}
	if !strings.Contains(body, `href="/?fortune=1#fortune">another</a>`) {
		t.Error(`"another" must link to the next quote on the home page`)
	}
	last := strconv.Itoa(len(fortunes) - 1)
	if !strings.Contains(get(t, a, "/?fortune="+last, nil).Body.String(), `href="/?fortune=0#fortune"`) {
		t.Error(`"another" must wrap around after the last quote`)
	}
	if !strings.Contains(get(t, a, "/?fortune=junk", nil).Body.String(), `class="fortune-text"`) {
		t.Error("a bad ?fortune value must fall back to the hourly quote")
	}
}

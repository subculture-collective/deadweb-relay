package main

// Authored pages and small CGI-style utilities added in the web-revival pass.
// Everything here is server-rendered, needs no JavaScript, and never fetches a
// visitor-supplied URL. Outbound links are hand-curated by the webmaster.

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode"
)

var processStart = time.Now().UTC()

// hotlineSlug is the site's slug in the Hotline Webring. The ring enrolls a
// site automatically the first time a visitor follows one of its links.
const hotlineSlug = "subcult_tv-onnwee"

type linkEntry struct {
	Name, URL, Note string
}

type linkGroup struct {
	Title string
	Links []linkEntry
}

// linksDirectory is the human-curated blogroll. Keep it small and honest:
// every entry was reachable when added. Dead links get removed, not rotated.
var linksDirectory = []linkGroup{
	{"places to make a page", []linkEntry{
		{"Neocities", "https://neocities.org/", "free static hosting. the GeoCities of now."},
		{"Nekoweb", "https://nekoweb.org/", "same idea, smaller, cat themed."},
		{"tilde.club", "https://tilde.club/", "a unix box with a ~user/ folder for you."},
		{"tildeverse", "https://tildeverse.org/", "more of those."},
		{"SpaceHey", "https://spacehey.com/", "myspace, again, on purpose."},
	}},
	{"finding things", []linkEntry{
		{"Wiby", "https://wiby.me/", "search engine for plain, non-commercial pages. has a surprise-me button."},
		{"Marginalia", "https://search.marginalia.nu/", "search that prefers text-heavy sites and ignores the spam."},
		{"theoldnet", "https://theoldnet.com/", "browse the web as it was on a given date."},
		{"the index", "https://theindex.fyi/", "directory of independent sites."},
		{"peelopaalu's directory", "https://peelopaalu.neocities.org/", "a thousand-plus hand-picked small sites."},
		{"ooh.directory", "https://ooh.directory/", "blogs, sorted by topic."},
		{"indieblog.page", "https://indieblog.page/", "random personal blog post. good for lunch breaks."},
	}},
	{"clubs and rings", []linkEntry{
		{"Hotline Webring", "https://hotlinewebring.club/", "a ring for pages with personality. this page is in it (see the webring box)."},
		{"XXIIVV webring", "https://webring.xxiivv.com/", "ring of hand-made sites."},
		{"geekring", "https://geekring.net/", "for the technically inclined."},
		{"fediring", "https://fediring.net/", "ring for people on the fediverse."},
		{"no-JS club", "https://no-js.club/", "sites that work without JavaScript. this one does."},
		{"512KB club", "https://512kb.club/", "sites whose whole homepage weighs under 512 kilobytes."},
		{"1MB club", "https://1mb.club/", "same idea, more generous."},
		{"IndieWeb", "https://indieweb.org/", "own your stuff, link it together."},
	}},
	{"hangouts", []linkEntry{
		{"32-Bit Cafe", "https://32bit.cafe/", "community for people who make websites for fun."},
		{"32-Bit Cafe: website ideas", "https://32bit.cafe/websiteideas/", "one huge page of things to put on a personal site. start here."},
		{"Melon King", "https://melonking.net/", "the site that pulls a lot of people into this. an artwork with a forum attached."},
		{"MelonLand forum", "https://forum.melonland.net/", "web revival forum. friendly."},
		{"Midnight Pub", "https://midnight.pub/", "a text-only bar. leave a note on the wall."},
		{"status.cafe", "https://status.cafe/", "one-line status updates, like AIM away messages."},
	}},
	{"graphics", []linkEntry{
		{"GifCities", "https://gifcities.org/", "search the GeoCities gif archive."},
		{"88x31 archive", "https://cyber.dabamos.de/88x31/", "thousands of tiny buttons."},
		{"eightyeightthirty.one", "https://eightyeightthirty.one/", "a graph of who links to whom via buttons."},
		{"buttons.neocities.org", "https://buttons.neocities.org/", "make your own."},
	}},
	{"museums and text", []linkEntry{
		{"Cameron's World", "https://www.cameronsworld.net/", "a collage of thousands of archived GeoCities pages. turn the sound on."},
		{"Low-tech Magazine", "https://solar.lowtechmagazine.com/", "solar-powered. goes offline when it's cloudy. that's the point."},
		{"Yesterweb", "https://yesterweb.org/", "archive of a web revival community and its manifesto."},
		{"Floodgap gopher", "https://gopher.floodgap.com/", "gopher still works. this is the front door."},
		{"Lynx", "https://lynx.invisible-island.net/", "the text browser this site is tested in."},
		{"nownownow", "https://nownownow.com/about", "the idea behind the /now page."},
	}},
}

func (a *app) linksPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	var b strings.Builder
	b.WriteString(`<p>Places I actually visit. No affiliate anything. If you run a small personal site, <a href="/guestbook/">sign the guestbook</a> with your URL and I will probably add you.</p>`)
	for _, g := range linksDirectory {
		fmt.Fprintf(&b, `<b class="box-title">%s</b><ul class="stars-list links-list">`, template.HTMLEscapeString(g.Title))
		for _, l := range g.Links {
			fmt.Fprintf(&b, `<li><a href="%s" rel="noopener">%s</a> <span class="small">%s</span></li>`, template.HTMLEscapeString(l.URL), template.HTMLEscapeString(l.Name), template.HTMLEscapeString(l.Note))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`<p class="small">Also as <a href="/blogroll.opml">blogroll.opml</a> and <a href="/links.txt">links.txt</a>. Things I still like about the web: pages that work in Lynx, personal homepages, weird little utilities, RSS, view source, URLs that keep working, and websites maintained by one person for an unreasonable number of years.</p>`)
	a.simplePage(w, r, "links", "cool links", b.String())
}

func (a *app) linksText(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	var b strings.Builder
	b.WriteString("COOL LINKS\n==========\n")
	for _, g := range linksDirectory {
		fmt.Fprintf(&b, "\n[%s]\n", g.Title)
		for _, l := range g.Links {
			fmt.Fprintf(&b, "%s\t%s\t%s\n", l.URL, l.Name, l.Note)
		}
	}
	a.text(w, b.String())
}

func (a *app) blogrollOPML(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><opml version="2.0"><head><title>`)
	b.WriteString(template.HTMLEscapeString(a.siteName + " blogroll"))
	fmt.Fprintf(&b, `</title><dateModified>%s</dateModified><ownerName>webmaster</ownerName></head><body>`, time.Now().UTC().Format(time.RFC1123Z))
	for _, g := range linksDirectory {
		fmt.Fprintf(&b, `<outline text="%s">`, template.HTMLEscapeString(g.Title))
		for _, l := range g.Links {
			fmt.Fprintf(&b, `<outline type="link" text="%s" title="%s" url="%s" htmlUrl="%s" description="%s"/>`, template.HTMLEscapeString(l.Name), template.HTMLEscapeString(l.Name), template.HTMLEscapeString(l.URL), template.HTMLEscapeString(l.URL), template.HTMLEscapeString(l.Note))
		}
		b.WriteString(`</outline>`)
	}
	b.WriteString(`</body></opml>`)
	w.Header().Set("Content-Type", "text/x-opml; charset=utf-8")
	_, _ = io.WriteString(w, b.String())
}

func (a *app) webringPage(w http.ResponseWriter, r *http.Request) {
	body := fmt.Sprintf(`<p class="center ring-nav">&lt;&lt; <a href="https://hotlinewebring.club/%[1]s/previous" rel="noopener">previous</a> | <a href="https://hotlinewebring.club/" rel="noopener">hotline webring</a> | <a href="https://hotlinewebring.club/%[1]s/next" rel="noopener">next</a> &gt;&gt;</p>
<p>This page is a stop on the <a href="https://hotlinewebring.club/" rel="noopener">Hotline Webring</a>, a ring of personal sites with some personality. Use the links above to wander off to a neighbour. Webrings are how you found things before search engines decided for you.</p>
<hr>
<p class="center ring-nav"><b>~*~ the deadweb ring ~*~</b><br>&lt;&lt; <a href="/links.html">previous</a> | <a href="/">random</a> | <a href="/archive/">next</a> &gt;&gt;</p>
<p class="small">The deadweb ring is local. It only goes around this site. If you run a tiny weird website, congratulations, you are now spiritually in it. Leave your URL in the <a href="/guestbook/">guestbook</a> and it may end up on the <a href="/links.html">links page</a>.</p>
<p><b>Want to link here?</b> There is an <a href="/buttons.html">88x31 button</a> for that.</p>`, hotlineSlug)
	a.simplePage(w, r, "webring", "webring", body)
}

func (a *app) buttonsPage(w http.ResponseWriter, r *http.Request) {
	snippet := fmt.Sprintf(`<a href="%s/"><img src="%s/static/button.png" width="88" height="31" alt="%s"></a>`, a.baseURL, a.baseURL, a.siteName)
	body := fmt.Sprintf(`<p>Every page needs a button. Here is mine. Save it to your own server (please don't hotlink; the modem can't take it) and paste the HTML below.</p>
<p class="center"><img src="/static/button.png" width="88" height="31" alt="%s"> &nbsp; <img src="/static/btn-site.svg" width="88" height="31" alt="%s (svg)"></p>
<pre class="snippet">%s</pre>
<p class="small">PNG at <a href="/static/button.png">/static/button.png</a>, SVG at <a href="/static/btn-site.svg">/static/btn-site.svg</a>.</p>
<hr>
<b class="box-title">the other buttons on this page</b>
<p>All drawn by hand in a text editor, which is either impressive or sad.</p>
<div class="buttons">
<img src="/static/btn-lynx.svg" width="88" height="31" alt="best viewed with lynx">
<img src="/static/btn-notepad.svg" width="88" height="31" alt="made with notepad">
<img src="/static/btn-html.svg" width="88" height="31" alt="valid-ish HTML 3.2">
<img src="/static/btn-nojs.svg" width="88" height="31" alt="JavaScript optional">
<img src="/static/btn-y2k.svg" width="88" height="31" alt="Y2K OK">
<img src="/static/btn-ring.svg" width="88" height="31" alt="member of the deadweb ring">
<img src="/static/btn-rss.svg" width="88" height="31" alt="RSS / Atom feed">
<img src="/static/btn-revival.svg" width="88" height="31" alt="web revival">
<img src="/static/btn-800.svg" width="88" height="31" alt="best viewed at 800x600">
<img src="/static/btn-cookies.svg" width="88" height="31" alt="no cookies">
<img src="/static/btn-text.svg" width="88" height="31" alt="text mode friendly">
</div>
<p class="small">Want thousands more? See the <a href="https://cyber.dabamos.de/88x31/" rel="noopener">88x31 archive</a>.</p>`, template.HTMLEscapeString(a.siteName), template.HTMLEscapeString(a.siteName), template.HTMLEscapeString(snippet))
	a.simplePage(w, r, "buttons", "88x31 buttons", body)
}

func (a *app) nowPage(w http.ResponseWriter, r *http.Request) {
	body := `<p class="small">A <a href="https://nownownow.com/about" rel="noopener">/now page</a>: what I'm up to, updated when I remember. Last touched 2026-09-25.</p>
<ul class="stars-list">
<li>rebuilding this page to look more like the pages I miss. more tiles, more buttons, more blinking.</li>
<li>reading through web revival sites and writing the good ones down on the <a href="/links.html">links page</a>.</li>
<li>collecting <a href="/buttons.html">88x31 buttons</a>. drawing my own because the old ones are somebody else's.</li>
<li>keeping the <a href="/notes/">public notes</a> and the <a href="/wall/">wall</a> running. they do not need much.</li>
<li>writing tiny <a href="/cgi-bin/">cgi-bin utilities</a> because a homepage should also be useful for something.</li>
<li>still trying to work out why the printer only works on thursdays.</li>
</ul>
<p>Not doing: adding accounts, adding JavaScript, adding a database.</p>
<p class="small">Also see <a href="/whatsnew.html">what's new</a> for what changed on the site itself.</p>`
	a.simplePage(w, r, "now", "/now", body)
}

func (a *app) sitemapPage(w http.ResponseWriter, r *http.Request) {
	body := `<p>Every page on this site, drawn as a tree because that is how sitemaps used to look.</p>
<pre class="tree">/
├── <a href="/guestbook/">guestbook/</a>          sign it. entries have their own urls.
├── <a href="/wall/">wall/</a>               one long public scratch wall
├── <a href="/chat/">chat/</a>               the wall as a slow chat room. refreshes itself.
├── <a href="/notes/">notes/</a>              public notes, folders appear when used
├── <a href="/files/">files/</a>              small text files
├── <a href="/search">search</a>              searches all of the above
├── <a href="/whatsnew.html">whatsnew.html</a>       recent changes everywhere
├── <a href="/now.html">now.html</a>            what i'm doing lately
├── <a href="/links.html">links.html</a>          places worth visiting
├── <a href="/webring/">webring/</a>            previous | next
├── <a href="/buttons.html">buttons.html</a>        88x31 buttons and how to link here
├── <a href="/cgi-bin/">cgi-bin/</a>            small utilities
├── <a href="/reference/">reference/</a>          plain-text reference sheets
├── <a href="/archive/">archive/</a>            old stuff
├── <a href="/tmp/">tmp/</a>                scratch, not actually temporary
├── <a href="/about.html">about.html</a>
├── <a href="/music.html">music.html</a>          under construction since forever
├── <a href="/my-computer.html">my-computer.html</a>
│
├── text mirrors: <a href="/index.txt">index.txt</a> <a href="/README.TXT">README.TXT</a> <a href="/help.txt">help.txt</a> <a href="/links.txt">links.txt</a> <a href="/recent.txt">recent.txt</a> <a href="/uptime.txt">uptime.txt</a>
├── feeds: <a href="/feed.atom">feed.atom</a> <a href="/feed.json">feed.json</a> <a href="/feed.ndjson">feed.ndjson</a> <a href="/blogroll.opml">blogroll.opml</a>
└── robots: <a href="/robots.txt">robots.txt</a> <a href="/sitemap.xml">sitemap.xml</a> <a href="/sitemap.txt">sitemap.txt</a> <a href="/humans.txt">humans.txt</a>
</pre>`
	a.simplePage(w, r, "site map", "site map", body)
}

// recentItem is one row of the cross-collection "what's new" listing.
type recentItem struct {
	Kind, Name, URL, Snippet string
	Time                     time.Time
}

func (a *app) recent(limit int) []recentItem {
	var out []recentItem
	for _, v := range a.feedItems() {
		t, _ := v["time"].(time.Time)
		body := fmt.Sprint(v["body"])
		out = append(out, recentItem{Kind: fmt.Sprint(v["kind"]), Name: fmt.Sprint(v["name"]), URL: fmt.Sprint(v["url"]), Snippet: clip(oneLine(body), 120), Time: t})
	}
	for _, f := range a.store.Files() {
		out = append(out, recentItem{Kind: "file", Name: f.Name, URL: fmt.Sprintf("/files/%d/%s", f.ID, f.Name), Snippet: fmt.Sprintf("%d bytes", f.Size), Time: f.Time})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (a *app) whatsNew(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	items := a.recent(60)
	if wantsJSON(r) {
		writeJSON(w, items)
		return
	}
	if wantsText(r) || r.URL.Path == "/recent.txt" {
		var b strings.Builder
		for _, v := range items {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", v.Time.Format(time.RFC3339), v.Kind, v.URL, oneLine(v.Name))
		}
		a.text(w, b.String())
		return
	}
	d := a.base("what's new")
	d.Heading = "what's new"
	d.Intro = "Recent changes across the guestbook, wall, notes, and files. Newest first."
	for _, v := range items {
		d.Items = append(d.Items, template.HTML(fmt.Sprintf(`<span class="small">%s</span> <b class="kind">%s</b> <a href="%s">%s</a><br><span class="small">%s</span>`, v.Time.Format("2006-01-02 15:04"), template.HTMLEscapeString(v.Kind), template.HTMLEscapeString(v.URL), template.HTMLEscapeString(v.Name), template.HTMLEscapeString(v.Snippet))))
	}
	if len(d.Items) == 0 {
		d.Intro += " Nothing yet."
	}
	a.render(w, r, a.tList, d)
}

func (a *app) uptime(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	up := time.Since(processStart).Truncate(time.Second)
	a.text(w, fmt.Sprintf("started: %s\nuptime:  %s\nnow:     %s\n\n(the process, not the site. the site has been up since whenever.)\n", processStart.Format(time.RFC3339), up, time.Now().UTC().Format(time.RFC3339)))
}

func (a *app) sitemapText(w http.ResponseWriter, r *http.Request) {
	var b strings.Builder
	for _, p := range a.sitemapPaths() {
		b.WriteString(a.baseURL + p + "\n")
	}
	a.text(w, b.String())
}

func (a *app) sitemapPaths() []string {
	return []string{"/", "/guestbook/", "/wall/", "/chat/", "/notes/", "/files/", "/search", "/whatsnew.html", "/now.html", "/links.html", "/webring/", "/buttons.html", "/cgi-bin/", "/about.html", "/archive/", "/write-by-get.html", "/write-by-get.txt", "/llms.txt", "/help.txt", "/feed.atom", "/reference/", "/reference/plain-text.txt", "/reference/text-formats.txt", "/reference/backup-checklist.txt", "/reference/changes.txt", "/reference/http-relay.txt"}
}

// ---- /cgi-bin/ ----------------------------------------------------------

var fortunes = []string{
	"robots.txt is not a security mechanism. it is a little note taped to the door for polite software.",
	"a protocol is sometimes just two people noticing the same pattern and agreeing not to change it.",
	"if one person writes something down and another knows where to look, you have accidentally invented messaging.",
	"URLs are addresses, not pages. if the address doesn't change, somebody else can find the same thing.",
	"HTTP was already an API before everybody started calling everything an API.",
	"html is for people. txt is for debugging. json is because computers are picky. same stuff.",
	"the counter is broken. it has always been broken. it goes up anyway.",
	"you don't need an account to leave something here. i hate sites that make you register to write three sentences.",
	"make a backup and put it somewhere safe. this sentence will age badly.",
	"everything is nicer without accounts.",
	"nobody should have to scroll past a logo.",
	"the weather widget was wrong more often than the actual sky.",
	"old things are kept because deleting things feels rude.",
	"simple ideas survive forever. ACK.",
	"the web is not dead. you are just not on the part that's alive.",
	"under construction is a state of mind.",
	"view source is a feature.",
	"a website is a place. treat it like one.",
	"the best time to make a personal homepage was 1997. the second best time is now.",
	"'HOLD' means almost the same thing everywhere: stop changing this for a minute.",
}

func (a *app) cgiIndex(w http.ResponseWriter, r *http.Request) {
	body := `<p>Small utilities that run on the server, the way <code>/cgi-bin/</code> used to. No JavaScript, no accounts, nothing stored. Each one answers in plain text so you can use it from a script, a text browser, or <code>curl</code>.</p>
<table class="cgi">
<tr><th>script</th><th>what it does</th></tr>
<tr><td><a href="/cgi-bin/env.cgi">env.cgi</a></td><td>echo the request headers your client sent (the classic "what does my browser tell you" page)</td></tr>
<tr><td><a href="/cgi-bin/ip.cgi">ip.cgi</a></td><td>your address as this server sees it. shown to you, not stored.</td></tr>
<tr><td><a href="/cgi-bin/time.cgi">time.cgi</a></td><td>the current time in every format a script might want</td></tr>
<tr><td><a href="/cgi-bin/uuid.cgi">uuid.cgi</a></td><td>a fresh random id. <code>?n=5</code> for more.</td></tr>
<tr><td><a href="/cgi-bin/sha256.cgi">sha256.cgi</a></td><td>sha-256 of <code>?q=</code> or of a POSTed body</td></tr>
<tr><td><a href="/cgi-bin/wc.cgi">wc.cgi</a></td><td>lines, words, characters, bytes of <code>?q=</code> or a POSTed body</td></tr>
<tr><td><a href="/cgi-bin/fortune.cgi">fortune.cgi</a></td><td>one line of questionable wisdom</td></tr>
<tr><td><a href="/cgi-bin/guestbook.cgi">guestbook.cgi</a></td><td>the guestbook, at its old address</td></tr>
</table>
<pre class="snippet">curl ` + a.baseURL + `/cgi-bin/time.cgi
curl -d 'hello world' ` + a.baseURL + `/cgi-bin/sha256.cgi
curl ` + a.baseURL + `/cgi-bin/fortune.cgi</pre>
<p class="small">Also useful and not a script: <a href="/uptime.txt">uptime.txt</a>, <a href="/recent.txt">recent.txt</a>, <a href="/links.txt">links.txt</a>.</p>`
	a.simplePage(w, r, "cgi-bin", "/cgi-bin/", body)
}

func (a *app) cgi(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/cgi-bin/")
	switch name {
	case "guestbook.cgi":
		a.guestbook(w, r)
		return
	case "env.cgi":
		if !getOnly(w, r) {
			return
		}
		var b strings.Builder
		fmt.Fprintf(&b, "REQUEST_METHOD=%s\nREQUEST_URI=%s\nSERVER_PROTOCOL=%s\n", r.Method, r.URL.RequestURI(), r.Proto)
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "HTTP_%s=%s\n", strings.ReplaceAll(strings.ToUpper(k), "-", "_"), strings.Join(r.Header.Values(k), ", "))
		}
		w.Header().Set("Cache-Control", "no-store")
		a.text(w, b.String())
	case "ip.cgi":
		if !getOnly(w, r) {
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		a.text(w, clientAddress(r)+"\n")
	case "time.cgi":
		if !getOnly(w, r) {
			return
		}
		now := time.Now().UTC()
		y, wk := now.ISOWeek()
		w.Header().Set("Cache-Control", "no-store")
		a.text(w, fmt.Sprintf("unix:     %d\nrfc3339:  %s\nhttp:     %s\ndate:     %s\niso-week: %d-W%02d\nday:      %d of %d\n", now.Unix(), now.Format(time.RFC3339), now.Format(http.TimeFormat), now.Format("2006-01-02"), y, wk, now.YearDay(), daysInYear(now.Year())))
	case "uuid.cgi":
		if !getOnly(w, r) {
			return
		}
		n := 1
		if q := r.URL.Query().Get("n"); q != "" {
			fmt.Sscanf(q, "%d", &n)
		}
		if n < 1 {
			n = 1
		}
		if n > 100 {
			n = 100
		}
		var b strings.Builder
		for i := 0; i < n; i++ {
			b.WriteString(uuidV4() + "\n")
		}
		w.Header().Set("Cache-Control", "no-store")
		a.text(w, b.String())
	case "fortune.cgi":
		if !getOnly(w, r) {
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		a.text(w, fortunes[rand.IntN(len(fortunes))]+"\n")
	case "sha256.cgi", "wc.cgi":
		input, ok, haveInput := a.cgiInput(w, r)
		if !ok {
			return
		}
		if !haveInput {
			label := "sha256"
			if name == "wc.cgi" {
				label = "count"
			}
			a.simplePage(w, r, name, "/cgi-bin/"+name, fmt.Sprintf(`<form method="post" action="/cgi-bin/%s"><p><textarea name="q" placeholder="paste text" aria-label="Text to process"></textarea></p><input type="submit" value="%s"></form><p class="small">Or: <code>curl -d 'text' %s/cgi-bin/%s</code>. Nothing you paste here is stored.</p>`, name, strings.ToUpper(label), a.baseURL, name))
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if name == "sha256.cgi" {
			sum := sha256.Sum256([]byte(input))
			a.text(w, hex.EncodeToString(sum[:])+"\n")
			return
		}
		lines := strings.Count(input, "\n")
		if len(input) > 0 && !strings.HasSuffix(input, "\n") {
			lines++
		}
		words := len(strings.FieldsFunc(input, unicode.IsSpace))
		a.text(w, fmt.Sprintf("lines: %d\nwords: %d\nchars: %d\nbytes: %d\n", lines, words, len([]rune(input)), len(input)))
	default:
		a.notFound(w, r)
	}
}

// cgiInput returns the text a utility should operate on: ?q= for GET, or the
// form field / raw body for POST. Nothing is stored or logged beyond the
// ordinary request line.
func (a *app) cgiInput(w http.ResponseWriter, r *http.Request) (input string, ok, have bool) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		q := r.URL.Query().Get("q")
		return q, true, q != ""
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, a.maxWrite)
		b, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "body too large or unreadable", http.StatusRequestEntityTooLarge)
			return "", false, false
		}
		raw := string(b)
		// A browser form sends q=...; a script usually sends the bare text.
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			if vals, err := url.ParseQuery(raw); err == nil && vals.Get("q") != "" {
				raw = vals.Get("q")
			}
		}
		if raw == "" {
			http.Error(w, "empty input", 400)
			return "", false, false
		}
		return raw, true, true
	default:
		methodNotAllowed(w, "GET, HEAD, POST, OPTIONS")
		return "", false, false
	}
}

func getOnly(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return false
	}
	return true
}

// clientAddress is for echoing back to the requester only. It trusts the
// first forwarded hop because the relay sits behind a known reverse proxy; it
// is never stored, which keeps the observatory's pseudonym policy intact.
func clientAddress(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func uuidV4() string {
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(rand.IntN(256))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

func daysInYear(y int) int {
	if y%4 == 0 && (y%100 != 0 || y%400 == 0) {
		return 366
	}
	return 365
}

// ---- guestbook extras ---------------------------------------------------

// moods are the text smileys the guestbook form offers. Stored as-is, so the
// allow-list doubles as validation.
var moods = []string{":-)", ":-D", ";-)", ":-P", ":-|", ":-(", "8-)", ">:-(", "0:-)", ":-o"}

func validMood(m string) bool {
	for _, v := range moods {
		if v == m {
			return true
		}
	}
	return false
}

func moodOptions() string {
	var b strings.Builder
	b.WriteString(`<select name="mood" aria-label="Mood (optional)"><option value="">mood</option>`)
	for _, m := range moods {
		fmt.Fprintf(&b, `<option value="%s">%s</option>`, template.HTMLEscapeString(m), template.HTMLEscapeString(m))
	}
	b.WriteString(`</select>`)
	return b.String()
}

// chatPage shows the wall as a slow chat room: newest at the bottom, a form
// underneath, and a plain <meta http-equiv="refresh"> so it updates itself
// without JavaScript. Same data as /wall/; nothing new is stored.
func (a *app) chatPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		a.wall(w, r) // shares validation and rate limits
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, POST, OPTIONS")
		return
	}
	items := a.store.Wall()
	if len(items) > 40 {
		items = items[len(items)-40:]
	}
	var b strings.Builder
	b.WriteString(`<p class="small">A slow chat room. It is the <a href="/wall/">wall</a>, shown newest-last, and the page reloads itself every 45 seconds, unless you are typing. No accounts. Say hi, or leave a note for whoever wanders in next.</p><div class="chat"><div class="chat-lines">`)
	for _, v := range items {
		fmt.Fprintf(&b, `<div class="line"><span class="small">%s</span> <b>%s</b>: %s</div>`, v.Time.Format("2006-01-02 15:04"), template.HTMLEscapeString(v.Name), template.HTMLEscapeString(clip(oneLine(v.Body), 500)))
	}
	if len(items) == 0 {
		b.WriteString(`<div class="line small">*** nobody here yet ***</div>`)
	}
	b.WriteString(`<div class="line small">*** you are here ***</div></div></div><form method="post" action="/chat/" class="chat-form"><input name="name" type="text" maxlength="80" placeholder="name" aria-label="Your name (optional)"> <input name="body" type="text" maxlength="500" placeholder="say something" aria-label="Message" required> <input type="submit" value="SEND"></form><p class="tiny">Without JavaScript, &lt;meta refresh&gt; does the reloading. lynx users: press ctrl+r.</p>` + fmt.Sprintf(byLinkHint, "/wall/?name=you&amp;post=hello"))
	d := a.base("chat")
	d.Heading = "chat room"
	d.Refresh = 45
	d.BodyHTML = template.HTML(b.String())
	a.render(w, r, a.tPlain, d)
}

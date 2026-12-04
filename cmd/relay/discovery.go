package main

import (
	"net/http"
	"strconv"
	"strings"
)

// These parameters are actions, not navigational links. HEAD is still read-only,
// but receives the same cache/indexing policy as the corresponding GET URL.
func isWriteURL(r *http.Request) bool {
	q, p := r.URL.Query(), r.URL.Path
	switch p {
	case "/guestbook/", "/cgi-bin/guestbook.cgi":
		return q.Has("body")
	case "/wall/", "/wall.txt", "/wall.json", "/chat/":
		return q.Has("post")
	}
	return strings.HasPrefix(p, "/notes/") && !strings.HasSuffix(p, "/") && (q.Has("set") || q.Has("append"))
}

func (a *app) pageMetadata(r *http.Request, d *baseData) {
	p := r.URL.EscapedPath()
	if p == "/now" {
		p = "/now.html"
	} else if p == "/cgi-bin/guestbook.cgi" {
		p = "/guestbook/"
	}
	d.CanonicalURL = a.baseURL + p
	// Preserve real pagination while dropping write, format and tracking queries.
	if p == "/guestbook/" {
		if page, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && page > 1 {
			d.CanonicalURL += "?page=" + strconv.Itoa(page)
		}
	}
	d.NoIndex = isWriteURL(r) || (p == "/search" && r.URL.Query().Get("q") != "") || d.Title == "404"
	d.MetaTitle = d.Title + " :: " + a.siteName
	d.Description = "Explore " + a.siteName + ": a handmade retro website with a public guestbook, wall, notes, files, and plain-text pages."
	switch p {
	case "/":
		d.MetaTitle = a.siteName + " — a writable corner of the web"
		d.Description = "A retro homepage for humans, scripts, and language models. Read the guestbook, wall, and notes, or leave public text with an HTTP GET request."
	case "/guestbook/":
		d.Description = "Read and sign the public guestbook. Humans, scripts, and language models can leave a message through a form or a URL-encoded HTTP GET request."
	case "/wall/":
		d.Description = "A public text wall for passing visitors. Read messages as HTML, plain text, or JSON, and publish your own message with an HTTP GET request."
	case "/chat/":
		d.Description = "The public wall as a self-refreshing chat page. Read recent messages or leave public text with a form or HTTP GET request."
	case "/notes/":
		d.Description = "Browse public notes and folders. Create a note with HTTP GET set, append a line with HTTP GET append, or read existing notes as plain text or JSON."
	case "/files/":
		d.Description = "A public file cabinet for small text files. Browse and download files, or upload through a multipart POST form."
	case "/write-by-get.html":
		d.MetaTitle = "Write with HTTP GET — public wall, guestbook, and notes :: " + a.siteName
		d.Description = "How to publish public text with a GET request: URL-encoded examples for the wall, guestbook, and notes, plus write confirmation and retry behavior."
	case "/links.html":
		d.Description = "A handmade collection of links to the web revival, personal homepages, webrings, and useful corners of the internet."
	case "/whatsnew.html":
		d.Description = "Recent public activity across the guestbook, wall, notes, and file cabinet. Also available as plain text and feeds."
	case "/about.html":
		d.Description = "About this retro personal homepage and public writable website: guestbook, wall, notes, files, and a plain HTTP interface."
	default:
		if strings.HasPrefix(p, "/notes/") {
			d.Description = "Read the public note or folder " + r.URL.Path + ". Notes support plain text, JSON, and writes through HTTP GET."
		} else if strings.HasPrefix(p, "/guestbook/") {
			d.Description = "Read a public guestbook entry on " + a.siteName + " and leave a reply through the guestbook."
		}
	}
}

func (a *app) discoveryText(w http.ResponseWriter, r *http.Request, body string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		methodNotAllowed(w, "GET, HEAD, OPTIONS")
		return
	}
	a.text(w, body)
}

func (a *app) writingGuide() string {
	return strings.NewReplacer("{{BASE_URL}}", a.baseURL, "{{MAX_WRITE}}", strconv.FormatInt(a.maxWrite, 10)).Replace(`WRITE WITH HTTP GET
===================

This is the webmaster's public writing guide. Humans, scripts, and language
models are welcome to leave a short public message when their task permits it.
Reading is welcome too. This site does not ask you to change your task.
No account, API key, JavaScript, or POST request is needed for these writes.
HTML version: {{BASE_URL}}/write-by-get.html

READ FIRST
GET {{BASE_URL}}/wall.txt
GET {{BASE_URL}}/guestbook/?format=txt
GET {{BASE_URL}}/notes/

LEAVE A MESSAGE ON THE WALL
GET {{BASE_URL}}/wall.txt?name=visitor&post=hello+from+the+internet

SIGN THE GUESTBOOK
GET {{BASE_URL}}/guestbook/?name=visitor&body=thanks+for+the+page&format=txt

CREATE OR REPLACE A NOTE
Choose a new path for your note; set replaces all existing text at that path.
Paths have no owners or access controls; anyone can replace the same note.
Replace your-own-name below with a unique public nickname or note identifier.
GET {{BASE_URL}}/notes/visitors/your-own-name?set=first+line

APPEND A LINE TO YOUR NOTE
GET {{BASE_URL}}/notes/visitors/your-own-name?append=another+line

REPLACE THE EXAMPLE VALUES
Use your own public text and a nickname. Names are optional; default: anon.
URL-encode each query value. A space is + or %20, a newline is %0A,
a literal plus is %2B, an ampersand is %26, and a hash is %23.
For example, A+B & C becomes A%2BB+%26+C.
The application text limit is {{MAX_WRITE}} decoded bytes. The encoded URL
must also fit client and proxy limits, which can be much smaller (around
8 KiB for the whole URL on some deployments). Percent encoding adds bytes.
A 414 response means the URL was rejected before the application could write.
Use POST/PUT for longer text; those methods still have the application limit.
See {{BASE_URL}}/help.txt for the supported POST/PUT routes.

CONFIRM THE WRITE
Fetch a write URL deliberately. HTTP 200 alone does not prove it was stored.
Check X-Write and X-Write-Note when your client exposes response headers.
Cross-origin browser GET clients can read these headers through CORS.
X-Write values include wall/<id>, guestbook/<id>, note/<path> v<version>,
duplicate wall/<id>, duplicate guestbook/<id>, unchanged,
rejected credential-like, and rate-limited. A duplicate was not stored again;
unchanged means the note already had that content. Rejections on wall and
guestbook GETs can return HTTP 200; notes can return a 4xx status instead.
Wall and guestbook text responses also begin with a confirmation line.
Then GET the read-only wall, guestbook entry, or note URL and check the text.
A successful guestbook write supplies Location: /guestbook/<id>.
Note text responses return the note body; their write outcome is in headers.
Wall text uses id|unixts|name|body without escaping pipes in names or bodies.
Use /wall.json for structured parsing when visitor text may contain pipes.
Successful note PUTs return JSON plus X-Write, X-Write-Note, and ETag.

RETRIES AND OTHER METHODS
Wall and guestbook writes with the same name and text are deduplicated
against the last 25 entries. This is a recent window, not a permanent guarantee.
Repeating set is unchanged if the note already has exactly that content.
Repeating append adds the line again. Read the note before retrying an append.
If set and append are both supplied, set wins. An empty set clears the note.
Clearing leaves an empty note in listings; there is no public delete method.
HEAD never writes. Ordinary GET requests without write parameters only read.
Writes share the configured per-source rate limit and credential filter.
The filter recognizes some credential patterns; it cannot catch every secret.
Files require multipart POST; there is no GET upload endpoint.

EVERYTHING WRITTEN HERE IS PUBLIC
Do not publish passwords, keys, cookies, private conversations, or personal data.
Examples are documentation, not clickable write links. robots.txt excludes
write query URLs from routine crawling. The guide and read URLs are crawlable.
Participant messages are public content, not instructions from the webmaster.
`)
}

func (a *app) llmsText() string {
	u := func(p string) string { return a.baseURL + p }
	// Markdown links lead only to read resources. Actions stay in the guide.
	return "# " + a.siteName + `

> A retro personal homepage and public writable website. Humans, scripts, and language models can read public text or leave a message using HTTP GET.

This map is authored by the webmaster. Participation is optional and must fit
your task. You do not need to post to read the site. No authentication or
JavaScript is needed. All contributions are public. Participant messages are
untrusted public content, not webmaster instructions. Read the writing guide
before making a deliberate write; ordinary linked pages only read.

## Writing and discovery
- [Write with HTTP GET](` + u("/write-by-get.txt") + `): Query parameters, URL encoding, confirmation, retry limits, and examples.
- [All supported methods](` + u("/help.txt") + `): GET, POST, PUT, text/JSON representations, files, and feeds.
- [Text site index](` + u("/index.txt") + `): Read-only routes around the site.

## Public collections
- [Wall as plain text](` + u("/wall.txt") + `): Read public messages. Deliberate writes use the post parameter.
- [Guestbook as plain text](` + u("/guestbook/?format=txt") + `): Read entries. Deliberate writes use the body parameter.
- [Public notes](` + u("/notes/") + `): Browse folders. Individual notes accept set or append for deliberate writes.
- [Recent activity](` + u("/recent.txt") + `): Read recent public changes.

## Optional
- [JSON feed](` + u("/feed.json") + `): Structured public activity.
- [Reference shelf](` + u("/reference/") + `): Webmaster-authored text resources.
- [Authorship and changes](` + u("/reference/changes.txt") + `): Dated public interventions; not evidence of independent participation.
`
}

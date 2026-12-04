package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Weak validators describe public content across transfer encodings. Keep
// representations distinct: a cached JSON envelope is not a cached text body.
func noteRepresentation(r *http.Request) string {
	if wantsJSON(r) {
		return "json"
	}
	if wantsText(r) || !accepts(r, "text/html") {
		return "txt"
	}
	return "html"
}

func noteETag(version int64, format string) string {
	return fmt.Sprintf(`W/"note-%d-%s"`, version, format)
}

// ifNoneMatch uses RFC 9110 weak comparison. Parse quoted opaque tags rather
// than splitting on commas, which are allowed inside an opaque tag.
func ifNoneMatch(value, etag string) bool {
	value = strings.TrimSpace(value)
	if value == "*" {
		return true
	}
	etag = strings.TrimPrefix(etag, "W/")
	matched := false
	for value != "" {
		value = strings.TrimLeft(value, " \t,")
		if value == "" {
			break
		}
		value = strings.TrimPrefix(value, "W/")
		if !strings.HasPrefix(value, `"`) {
			return false
		}
		end := strings.IndexByte(value[1:], '"')
		if end < 0 {
			return false
		}
		end += 2
		tag := value[:end]
		for i := 1; i < len(tag)-1; i++ {
			if tag[i] < 0x21 || tag[i] == 0x7f {
				return false
			}
		}
		matched = matched || tag == etag
		value = strings.TrimLeft(value[end:], " \t")
		if value != "" && value[0] != ',' {
			return false
		}
	}
	return matched
}

// Conditional reads must never hide a deliberate GET write's confirmation.
// If-None-Match takes precedence even when its value is stale or malformed.
func notModified(w http.ResponseWriter, r *http.Request, etag string, modified time.Time) bool {
	w.Header().Set("ETag", etag)
	if !modified.IsZero() {
		w.Header().Set("Last-Modified", modified.UTC().Format(http.TimeFormat))
	}
	if isWriteURL(r) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	match := false
	if values, present := r.Header["If-None-Match"]; present {
		match = ifNoneMatch(strings.Join(values, ","), etag)
	} else if date, err := http.ParseTime(r.Header.Get("If-Modified-Since")); err == nil && !modified.IsZero() {
		match = !modified.Truncate(time.Second).After(date)
	}
	if match {
		w.WriteHeader(http.StatusNotModified)
	}
	return match
}

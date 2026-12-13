/*
 * Live-reload middleware
 *
 * © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
 *
 * SPDX-License-Identifier: GPL-3.0-or-later
 *
 * See LICENSE for the license terms.
 */

package middleware

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ReloadPath is the default SSE endpoint used by Reload.
const ReloadPath = "/__reload"

// instanceID changes on every process start. A page reloads only when it
// reconnects to a different server (e.g. after the binary is restarted), so a
// transient network drop against the same process does not cause a reload.
var instanceID = strconv.FormatInt(time.Now().UnixNano(), 36)

// Reload injects a live-reload script into HTML responses. The script keeps an
// EventSource open; when the process restarts the browser reconnects, sees a
// new server ID and reloads the page. EventSource already handles retries, and
// the "retry" field makes them fast. ctx is canceled on shutdown so open streams
// do not block http.Server.Shutdown.
//
// The optional endpoint overrides ReloadPath. The returned middleware has no
// dependency on other files in this package, so it can be copied as-is.
func Reload(ctx context.Context, endpoint ...string) func(http.Handler) http.Handler {
	path := ReloadPath
	if len(endpoint) > 0 && endpoint[0] != "" {
		path = endpoint[0]
	}
	// The id is closure-local: no globals are added to the page.
	script := []byte(`<script>(()=>{let id;new EventSource("` + path +
		`").onmessage=e=>{if(id&&e.data!==id)location.reload();id=e.data}})()</script>`)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == path {
				serveReload(ctx, w, r)
				return
			}
			i := &injectWriter{ResponseWriter: w, script: script}
			next.ServeHTTP(i, r)
			i.commit()
		})
	}
}

func serveReload(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "retry: 250\ndata: %s\n\n", instanceID)
	f.Flush()
	// The stream closes when the client disconnects or the app shuts down.
	select {
	case <-ctx.Done():
	case <-r.Context().Done():
	}
}

// injectWriter buffers a response so Reload can insert its script right before
// </body>. Status code and headers set by the handler are preserved.
type injectWriter struct {
	http.ResponseWriter
	script []byte
	body   bytes.Buffer
	status int
}

func (w *injectWriter) WriteHeader(status int) { w.status = status }

func (w *injectWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func (w *injectWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *injectWriter) commit() {
	body := w.body.Bytes()
	if strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		if i := bytes.Index(body, []byte("</body>")); i >= 0 {
			var b bytes.Buffer
			b.Write(body[:i])
			b.Write(w.script)
			b.Write(body[i:])
			body = b.Bytes()
		}
	}
	if w.status == 0 {
		w.status = http.StatusOK
	}
	w.ResponseWriter.WriteHeader(w.status)
	_, _ = w.ResponseWriter.Write(body)
}

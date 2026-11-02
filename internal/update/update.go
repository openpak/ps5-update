// Package update answers the PS5/PS4 firmware update check with "nothing newer".
//
// Every list names the version the console already runs (or the configured one) and carries
// no image URL, so the console has nothing to download. PUP downloads are never served.
package update

import (
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/openpak/ps5-common/httpx"

	"openpak/ps5-update/internal/config"
)

var regionRe = regexp.MustCompile(`^[a-z]{2,3}$`)

// versionParams are query keys a console might use to report its firmware (all unverified).
var versionParams = []string{"version", "sysver", "sys_ver", "fw", "v"}

// Handler serves the update endpoints. defaultVersion is announced when the request carries none.
func Handler(defaultVersion string, log *slog.Logger) http.Handler {
	m := httpx.Mux()
	s := &server{version: defaultVersion, log: log}
	m.HandleFunc("GET /update/ps4/list/{region}/ps4-updatelist.xml", s.ps4List)
	m.HandleFunc("GET /update/ps5/", s.ps5)
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { s.note(r, "root"); http.NotFound(w, r) })
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { s.note(r, "unknown"); http.NotFound(w, r) })
	return m
}

type server struct {
	version string
	log     *slog.Logger
}

// note logs the full request so the real paths can be learned from a console.
func (s *server) note(r *http.Request, kind string) {
	s.log.Info("update-request", "kind", kind, "method", r.Method, "host", r.Host, "path", r.URL.Path,
		"query", r.URL.RawQuery, "ua", r.UserAgent())
}

// reported returns the version the console sent, or the configured default.
func (s *server) reported(r *http.Request) string {
	q := r.URL.Query()
	for _, k := range versionParams {
		if v := q.Get(k); config.ValidVersion(v) {
			return v
		}
	}
	return s.version
}

func (s *server) ps4List(w http.ResponseWriter, r *http.Request) {
	s.note(r, "ps4-list")
	region := strings.ToLower(r.PathValue("region"))
	if !regionRe.MatchString(region) {
		http.NotFound(w, r)
		return
	}
	writeXML(w, List(region, s.reported(r)))
}

func (s *server) ps5(w http.ResponseWriter, r *http.Request) {
	s.note(r, "ps5")
	if strings.EqualFold(path.Ext(r.URL.Path), ".pup") {
		http.NotFound(w, r) // never a PUP download
		return
	}
	writeXML(w, List("us", s.reported(r)))
}

// List builds the no-update document: the forced and the only listed system version is the
// one the console already runs; there is no image element.
func List(region, version string) string {
	return fmt.Sprintf(`<?xml version="1.0" ?>
<update_data_list>
	<region id="%s">
		<force_update>
			<system_pup label="%s"/>
		</force_update>
		<system_pup label="%s"/>
	</region>
</update_data_list>
`, region, version, version)
}

func writeXML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/xml")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

package update

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, target string) (int, string, string) {
	t.Helper()
	w := httptest.NewRecorder()
	Handler("13.60", slog.New(slog.NewTextHandler(io.Discard, nil))).ServeHTTP(w, httptest.NewRequest("GET", target, nil))
	return w.Code, w.Body.String(), w.Header().Get("Content-Type")
}

func TestPS4List(t *testing.T) {
	c, b, ct := get(t, "/update/ps4/list/us/ps4-updatelist.xml")
	if c != 200 || ct != "text/xml" || !strings.Contains(b, `<region id="us">`) ||
		!strings.Contains(b, `<system_pup label="13.60"/>`) || strings.Contains(b, "image") {
		t.Fatalf("%d %s %s", c, ct, b)
	}
}

func TestReportedVersionWins(t *testing.T) {
	_, b, _ := get(t, "/update/ps5/official/key/list.xml?sysver=9.20")
	if !strings.Contains(b, `label="9.20"`) || strings.Contains(b, "13.60") {
		t.Fatal(b)
	}
	_, b, _ = get(t, "/update/ps5/x?version=<script>")
	if !strings.Contains(b, `label="13.60"`) {
		t.Fatal(b)
	}
}

func TestPS5CatchAllNeverPUP(t *testing.T) {
	if c, _, _ := get(t, "/update/ps5/official/k/image/2026_1027/sys_x/PS5UPDATE.PUP"); c != 404 {
		t.Fatalf("pup served: %d", c)
	}
	if c, b, _ := get(t, "/update/ps5/anything/at/all"); c != 200 || !strings.Contains(b, "13.60") {
		t.Fatalf("%d %s", c, b)
	}
}

func TestRegionRejectedAndUnknown(t *testing.T) {
	if c, _, _ := get(t, "/update/ps4/list/%3Cx%3E/ps4-updatelist.xml"); c != 404 {
		t.Fatal(c)
	}
	for _, p := range []string{"/", "/other"} {
		if c, _, _ := get(t, p); c != http.StatusNotFound {
			t.Fatal(p, c)
		}
	}
	if c, _, _ := get(t, "/healthz"); c != 200 {
		t.Fatal(c)
	}
}

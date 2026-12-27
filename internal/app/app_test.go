package app_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Teslyar75/GO_New_MyLingoStar-/internal/app"
	"github.com/Teslyar75/Go_Web_Star_Typing/pkg/mylingo"
)

func TestRoutesIncludeMyLingoContract(t *testing.T) {
	routes := mylingo.Routes()
	if len(routes) == 0 {
		t.Fatal("empty routes")
	}
	need := []string{
		"GET /api/languages",
		"GET /api/tts/voices",
		"GET /api/teacher/groups",
		"GET /api/english/sets",
		"GET /api/catalog/gutenberg/popular",
	}
	for _, want := range need {
		found := false
		for _, r := range routes {
			if r == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing route %s in %v", want, routes)
		}
	}
	if mylingo.ProtocolVersion != 1 {
		t.Fatalf("protocol %d", mylingo.ProtocolVersion)
	}
}

func TestStandaloneServesModuleAndAPI(t *testing.T) {
	h := openApp(t, "")
	assertRedirect(t, h, "/", "/mobile-module/")
	assertContains(t, h, "/healthz", "ok")
	assertContains(t, h, "/mobile-module/", "MyLingoStar")
	assertContains(t, h, "/mobile-module/manifest.webmanifest", "mylingostar")
	assertContains(t, h, "/mobile-module/app.js", "mylingo-module")
	assertOK(t, h, "GET", "/api/languages", "")
	assertOK(t, h, "GET", "/api/tts/voices", "")

	token := register(t, h, "LingoPilot", "1234")
	assertAuthOK(t, h, "/api/languages/de/path", token)
	assertAuthOK(t, h, "/api/english/sets", token)
	assertAuthOK(t, h, "/api/teacher/mine", token)

	w := call(h, "GET", "/api/teacher/groups", "", "Authorization", "Bearer "+token)
	if w.Code != http.StatusForbidden && w.Code != http.StatusOK {
		t.Fatalf("/api/teacher/groups: %d %s", w.Code, w.Body.String())
	}
}

func TestMobileModuleDirOverridesEmbed(t *testing.T) {
	dir := t.TempDir()
	module := filepath.Join(dir, "expo-export")
	if err := os.MkdirAll(module, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(module, "index.html"), []byte("<html>expo-mylingostar</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := openApp(t, module)
	assertContains(t, h, "/mobile-module/", "expo-mylingostar")
}

func openApp(t *testing.T, mobileDir string) http.Handler {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TRANSLATE_OFFLINE", "1")
	h, err := app.New(app.Config{
		DataDir:          dir,
		Database:         filepath.Join(dir, "star_typing.db"),
		TTSCacheDir:      filepath.Join(dir, "tts"),
		MobileDir:        mobileDir,
		Listen:           "127.0.0.1:0",
		NoLimits:         true,
		TranslateOffline: true,
		SecretKey:        "01234567890123456789012345678901xx",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	if _, err := os.Stat(filepath.Join(dir, "star_typing.db")); err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	return h
}

func register(t *testing.T, h http.Handler, callsign, pin string) string {
	t.Helper()
	w := call(h, "POST", "/api/pilots/register", `{"callsign":"`+callsign+`","pin":"`+pin+`"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("register: %d %s", w.Code, w.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	tok, _ := out["token"].(string)
	if tok == "" {
		t.Fatalf("no token: %s", w.Body.String())
	}
	return tok
}

func assertOK(t *testing.T, h http.Handler, method, path, body string) {
	t.Helper()
	w := call(h, method, path, body)
	if w.Code != http.StatusOK {
		t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
	}
}

func assertAuthOK(t *testing.T, h http.Handler, path, token string) {
	t.Helper()
	w := call(h, "GET", path, "", "Authorization", "Bearer "+token)
	if w.Code != http.StatusOK {
		b, _ := io.ReadAll(w.Body)
		t.Fatalf("%s: %d %s", path, w.Code, b)
	}
}

func assertContains(t *testing.T, h http.Handler, path, want string) {
	t.Helper()
	w := call(h, "GET", path, "")
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(strings.ToLower(body), strings.ToLower(want)) {
		t.Fatalf("%s: %d %s", path, w.Code, body)
	}
}

func assertRedirect(t *testing.T, h http.Handler, path, loc string) {
	t.Helper()
	w := call(h, "GET", path, "")
	if w.Code != http.StatusFound && w.Code != http.StatusMovedPermanently {
		t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
	}
	if got := w.Header().Get("Location"); got != loc {
		t.Fatalf("location %q", got)
	}
}

func call(h http.Handler, method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	var rdr io.Reader
	if body != "" {
		rdr = bytes.NewReader([]byte(body))
	}
	r := httptest.NewRequest(method, path, rdr)
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

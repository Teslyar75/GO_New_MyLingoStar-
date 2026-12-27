// Package app wires the MyLingoStar standalone HTTP server around pkg/mylingo.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/Teslyar75/GO_New_MyLingoStar-/internal/webui"
	"github.com/Teslyar75/Go_Web_Star_Typing/pkg/mylingo"
)

const defaultListen = "127.0.0.1:8090"

// Config is the standalone MyLingoStar process configuration.
type Config struct {
	Listen           string
	Database         string
	DataDir          string
	MobileDir        string
	TTSCacheDir      string
	TranslateOffline bool
	SecretKey        string
	NoLimits         bool
}

// DefaultConfig fills empty fields from the process environment.
func DefaultConfig() Config {
	return Config{}.withDefaults()
}

func (c Config) withDefaults() Config {
	if c.DataDir == "" {
		c.DataDir = envOr("DATA_DIR", "data")
	}
	c.DataDir = filepath.Clean(c.DataDir)
	if c.Database == "" {
		c.Database = envOr("DATABASE", filepath.Join(c.DataDir, "star_typing.db"))
	}
	c.Database = filepath.Clean(c.Database)
	if c.MobileDir == "" {
		c.MobileDir = strings.TrimSpace(os.Getenv("MOBILE_MODULE_DIR"))
	}
	if c.TTSCacheDir == "" {
		c.TTSCacheDir = envOr("TTS_CACHE_DIR", filepath.Join(c.DataDir, "tts"))
	}
	if c.Listen == "" {
		c.Listen = firstListen(envOr("LISTEN", defaultListen))
	} else {
		c.Listen = firstListen(c.Listen)
	}
	if c.SecretKey == "" {
		c.SecretKey = os.Getenv("SECRET_KEY")
	}
	if !c.TranslateOffline {
		c.TranslateOffline = truthy(os.Getenv("TRANSLATE_OFFLINE"))
	}
	if !c.NoLimits && os.Getenv("NO_LIMITS") == "1" {
		c.NoLimits = true
	}
	return c
}

func (c Config) applyEnv() {
	_ = os.Setenv("DATA_DIR", c.DataDir)
	_ = os.Setenv("DATABASE", c.Database)
	_ = os.Setenv("TTS_CACHE_DIR", c.TTSCacheDir)
	if c.MobileDir != "" {
		_ = os.Setenv("MOBILE_MODULE_DIR", c.MobileDir)
	}
	if c.TranslateOffline {
		_ = os.Setenv("TRANSLATE_OFFLINE", "1")
	}
}

func (c Config) options() mylingo.Options {
	return mylingo.Options{
		Database:    c.Database,
		DataDir:     c.DataDir,
		MobileDir:   c.MobileDir,
		TTSCacheDir: c.TTSCacheDir,
		Listen:      c.Listen,
		SecretKey:   c.SecretKey,
		NoLimits:    c.NoLimits,
	}
}

// Handler is the MyLingoStar HTTP surface: core API plus /mobile-module/.
type Handler struct {
	core    http.Handler
	closeFn func() error
	module  http.Handler
	cfg     Config
}

// New opens star_typing.db and builds the HTTP handler.
func New(cfg Config) (*Handler, error) {
	cfg = cfg.withDefaults()
	cfg.applyEnv()

	core, closeFn, err := mylingo.NewHandler(cfg.options())
	if err != nil {
		return nil, err
	}

	h := &Handler{core: core, closeFn: closeFn, cfg: cfg}
	if !moduleReady(cfg.MobileDir) {
		h.module = webui.Handler()
	}
	return h, nil
}

func moduleReady(dir string) bool {
	if dir == "" {
		return false
	}
	st, err := os.Stat(filepath.Join(dir, "index.html"))
	return err == nil && !st.IsDir()
}

// Close releases the SQLite connection.
func (h *Handler) Close() error {
	if h == nil || h.closeFn == nil {
		return nil
	}
	return h.closeFn()
}

// Config returns the resolved configuration.
func (h *Handler) Config() Config {
	if h == nil {
		return Config{}
	}
	return h.cfg
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := path.Clean("/" + r.URL.Path)
	if p == "/" {
		http.Redirect(w, r, webui.MountPath, http.StatusFound)
		return
	}
	if h.module != nil && webui.Owns(p) {
		h.module.ServeHTTP(w, r)
		return
	}
	h.core.ServeHTTP(w, r)
}

// Serve starts the standalone server and shuts it down when ctx is cancelled.
func Serve(ctx context.Context, cfg Config) error {
	if ctx == nil {
		ctx = context.Background()
	}
	h, err := New(cfg)
	if err != nil {
		return err
	}
	defer h.Close()

	ln, err := net.Listen("tcp", h.cfg.Listen)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelDebug),
	}
	errc := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errc <- err
	}()
	slog.Info("mylingo", "address", "http://"+ln.Addr().String(), "db", h.cfg.Database, "module", moduleSource(h))

	select {
	case <-ctx.Done():
	case err = <-errc:
		_ = shutdownHTTP(srv)
		return err
	}
	if err := shutdownHTTP(srv); err != nil {
		return err
	}
	return <-errc
}

func moduleSource(h *Handler) string {
	if h.module != nil {
		return "embedded"
	}
	return h.cfg.MobileDir
}

func shutdownHTTP(srv *http.Server) error {
	quiet, done := context.WithTimeout(context.Background(), 15*time.Second)
	defer done()
	return srv.Shutdown(quiet)
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func firstListen(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, ','); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	if s == "" {
		return defaultListen
	}
	return s
}

func truthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// ListenAddr is the resolved listen address after defaults.
func (c Config) ListenAddr() string {
	return c.withDefaults().Listen
}

// String describes the process for logs.
func (c Config) String() string {
	c = c.withDefaults()
	return fmt.Sprintf("listen=%s db=%s module=%s", c.Listen, c.Database, c.MobileDir)
}

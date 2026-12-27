// mylingo — автономный сервер MyLingoStar на чистом Go.
// Раздаёт /mobile-module/, /api и ту же star_typing.db, что и Star Typing.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Teslyar75/GO_New_MyLingoStar-/internal/app"
)

func main() {
	cfg := app.DefaultConfig()
	flag.StringVar(&cfg.Listen, "listen", cfg.Listen, "адрес HTTP (LISTEN)")
	flag.StringVar(&cfg.Database, "database", cfg.Database, "файл SQLite star_typing.db (DATABASE)")
	flag.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "каталог данных (DATA_DIR)")
	flag.StringVar(&cfg.MobileDir, "mobile-module-dir", cfg.MobileDir, "веб-сборка модуля (MOBILE_MODULE_DIR)")
	flag.StringVar(&cfg.TTSCacheDir, "tts-cache-dir", cfg.TTSCacheDir, "кэш озвучки (TTS_CACHE_DIR)")
	flag.StringVar(&cfg.SecretKey, "secret-key", cfg.SecretKey, "ключ JWT не короче 32 знаков (SECRET_KEY)")
	flag.BoolVar(&cfg.TranslateOffline, "translate-offline", cfg.TranslateOffline, "не ходить в сеть за переводом (TRANSLATE_OFFLINE)")
	flag.BoolVar(&cfg.NoLimits, "no-limits", cfg.NoLimits, "отключить лимиты запросов (NO_LIMITS=1)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Serve(ctx, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

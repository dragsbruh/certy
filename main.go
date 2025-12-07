package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	if os.Getenv("DEV") != "" {
		log.Logger = log.With().Logger().Output(zerolog.NewConsoleWriter()).Level(zerolog.DebugLevel)
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":80"
	}

	authString := os.Getenv("AUTH")
	if authString == "" {
		log.Fatal().Msg("AUTH env var not set")
	}

	certsDir := os.Getenv("CERTS_DIR")
	if certsDir == "" {
		log.Fatal().Msg("CERTS_DIR env var not set")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	server := http.Server{
		Addr:    addr,
		Handler: Router(authString, certsDir),
	}

	go func() {
		log.Info().Str("addr", addr).Msg("listening on address")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("error in listen and serve")
		}
	}()

	<-ctx.Done()

	sctx, scancel := context.WithTimeout(ctx, time.Second*5)
	defer scancel()

	if err := server.Shutdown(sctx); err != nil {
		log.Fatal().Err(err).Msg("error in shutdown")
	} else {
		log.Info().Msg("server shutdown success")
	}
}

func Router(authString, certsDir string) http.Handler {
	router := http.NewServeMux()

	router.HandleFunc("/{domain}/{file}", func(w http.ResponseWriter, r *http.Request) {
		fileName := r.PathValue("file")
		domain := r.PathValue("domain")

		file, err := os.Open(filepath.Join(certsDir, domain, fileName))
		if err != nil {
			if os.IsNotExist(err) {
				w.WriteHeader(404)
				w.Write([]byte("file not found"))
				return
			}

			log.Err(err).Str("file", fileName).Msg("error opening cert file")
			w.WriteHeader(500)
			w.Write([]byte("internal server error"))
			return
		}
		defer file.Close()

		w.Header().Set("Content-Type", "application/x-pem-file")
		w.WriteHeader(200)
		io.Copy(w, file)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != authString {
			log.Warn().Str("xff", r.Header.Get("X-Forwarded-For")).Str("cf_ip", r.Header.Get("Cf-Connecting-IP")).Str("ip", r.RemoteAddr).Msg("unauthorized request")
			w.WriteHeader(401)
			w.Write([]byte("unauthorized"))
			return
		}

		router.ServeHTTP(w, r)
	})
}

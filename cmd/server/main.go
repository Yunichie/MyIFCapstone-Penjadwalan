package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	migrasi "github.com/Yunichie/MyIFCapstone-Penjadwalan/db"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/auth"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/clock"
	"github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/config"
	apihttp "github.com/Yunichie/MyIFCapstone-Penjadwalan/internal/http"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "GET /healthz on this machine and exit 0 if it returns 200")
	flag.Parse()
	if *healthcheck {
		os.Exit(checkHealth())
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// checkHealth reads only PORT, so it works without the app's secrets.
func checkHealth() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8111"
	}
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://localhost:" + port + "/healthz")
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := migrasi.Migrate(ctx, db); err != nil {
		return err
	}
	if err := auth.EnsureCoordinator(ctx, db, cfg.CoordinatorIdentity, cfg.InitialPassword); err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           apihttp.New(db, cfg, clock.Real).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errc := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s", cfg.Port)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

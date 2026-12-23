package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hsl-rt-feed-collector/internal/recorder"
)

const (
	queueSize     = 100_000
	checkInterval = time.Minute
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	if err := run(); err != nil {
		log.Fatalf("Stopped with error: %v", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.dataDir, 0o755); err != nil {
		return err
	}
	// A full disk is not an error, so systemd's Restart=on-failure does not loop.
	if full, err := diskFull(cfg.dataDir, cfg.minFreeGB); full || err != nil {
		return err
	}
	log.Printf("Starting: broker %s, topic %s, client %s, data %s",
		cfg.broker, cfg.topic, cfg.clientID, cfg.dataDir)

	rec := recorder.New(cfg.dataDir, queueSize)
	recorderDone := make(chan error, 1)
	go func() {
		recorderDone <- rec.Run()
		stop()
	}()

	cm, err := connect(ctx, cfg, rec)
	if err != nil {
		return err
	}

	monitor(ctx, stop, cfg, rec)

	log.Print("Stopping")
	// No callback can push once the connection manager is done, so closing is safe.
	<-cm.Done()
	rec.Close()
	err = <-recorderDone
	logCounters(rec)
	return err
}

func monitor(ctx context.Context, stop context.CancelFunc, cfg config, rec *recorder.Recorder) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			logCounters(rec)
			full, err := diskFull(cfg.dataDir, cfg.minFreeGB)
			if err != nil {
				log.Print(err)
			}
			if full {
				stop()
			}
		}
	}
}

func logCounters(rec *recorder.Recorder) {
	c := rec.Counters()
	log.Printf("Counters: received %d, written %d, dropped %d, queued %d",
		c.Received, c.Written, c.Dropped, c.Queued)
}

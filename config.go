package main

import (
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"strconv"
)

type config struct {
	broker    *url.URL
	topic     string
	clientID  string
	dataDir   string
	minFreeGB float64
}

func loadConfig() (config, error) {
	broker, err := url.Parse(env("BROKER_URL", "mqtts://mqtt.hsl.fi:8883"))
	if err != nil {
		return config{}, fmt.Errorf("BROKER_URL: %w", err)
	}
	minFreeGB, err := strconv.ParseFloat(env("MIN_FREE_GB", "5"), 64)
	if err != nil {
		return config{}, fmt.Errorf("MIN_FREE_GB: %w", err)
	}
	return config{
		broker:    broker,
		topic:     env("TOPIC", "/hfp/v2/journey/#"),
		clientID:  env("CLIENT_ID", fmt.Sprintf("phuongnhhslrt%08x", rand.Uint32())),
		dataDir:   env("DATA_DIR", "data/raw"),
		minFreeGB: minFreeGB,
	}, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

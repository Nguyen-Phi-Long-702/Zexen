package config

import (
	"errors"
	"os"
	"regexp"
	"strconv"
)

type Config struct {
	Addr        string
	URL         string
	Key         string
	Publishable string
}

var origin = regexp.MustCompile(`^https://[a-z0-9-]+\.supabase\.co$`)
var secret = regexp.MustCompile(`^sb_secret_[A-Za-z0-9_-]+$`)
var publishable = regexp.MustCompile(`^sb_publishable_[A-Za-z0-9_-]+$`)

func Load() (Config, error) {
	port, err := strconv.ParseUint(os.Getenv("PORT"), 10, 16)
	if err != nil || port == 0 {
		return Config{}, errors.New("invalid PORT")
	}
	cfg := Config{Addr: "0.0.0.0:" + strconv.Itoa(int(port))}
	url, key := os.Getenv("SUPABASE_URL"), os.Getenv("SUPABASE_SECRET_KEY")
	if origin.MatchString(url) && secret.MatchString(key) {
		cfg.URL, cfg.Key = url, key
		if pk := os.Getenv("SUPABASE_PUBLISHABLE_KEY"); publishable.MatchString(pk) {
			cfg.Publishable = pk
		}
	}
	return cfg, nil
}

package docs

import (
	ocisapi "github.com/skilld-labs/go-ocis-api"
)

type Config struct {
	Host     string
	Username string
	Password string
}

func New(cfg Config) *ocisapi.Client {
	client := ocisapi.NewClient("https", cfg.Host, "443", cfg.Username, cfg.Password, true)
	return client
}

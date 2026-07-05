package main

import (
	"log"

	"github.com/ink-pwd/ExchangeKeeper/internal/app"
	"github.com/ink-pwd/ExchangeKeeper/internal/config"
)

func main() {
	var (
		err error
		cfg *config.Config
		a   *app.App
	)
	cfg, err = config.Load()
	if err != nil {
		log.Fatalf("[FATAL] load config: %s", err.Error())
	}
	a = app.NewApp(cfg)
	log.Printf("[INFO] server start on \"%s\"", cfg.Addr)
	log.Printf("[INFO] grpc port \"%s\"", cfg.Port)
	err = a.Run()
	if err != nil {
		log.Fatalf("[FATAL] app: %s", err.Error())
	}
}

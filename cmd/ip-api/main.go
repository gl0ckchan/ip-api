package main

import (
	"ip-api/internal/app"
	"ip-api/internal/config"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		panic(err)
	}

	application, err := app.New(cfg)
	if err != nil {
		panic(err)
	}
	if err = application.Run(); err != nil {
		panic(err)
	}
}

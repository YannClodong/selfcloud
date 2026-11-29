package main

import (
	"context"
	"flag"
	"log"

	"github.com/YannClodong/selfcloud/selfcloud_backend"
	"github.com/spf13/viper"
)

func main() {
	configFile := flag.String("config", "config.yaml", "path to the configuration file")
	flag.Parse()

	viper.SetConfigFile(*configFile)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("load configuration: %v", err)
	}
	if err := viper.BindEnv("oidc.login_cookie_key", "OIDC_LOGIN_COOKIE_KEY"); err != nil {
		log.Fatalf("bind login cookie key: %v", err)
	}

	if err := selfcloud_backend.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

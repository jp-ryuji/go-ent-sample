package infra

import (
	"entdemo/ent"
	"fmt"
	"log"
	"strconv"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Config struct {
	Host     string `env:"DB_HOST" envDefault:"localhost"`
	Port     int    `env:"DB_PORT" envDefault:"5433"`
	User     string `env:"DB_USER,required"`
	Name     string `env:"DB_NAME,required"`
	Password string `env:"DB_PASSWORD,required"`
}

func Initialize() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func SetupDB() *ent.Client {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		log.Fatal(err)
	}
	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s password=%s sslmode=disable",
		cfg.Host,
		strconv.Itoa(cfg.Port),
		cfg.User,
		cfg.Name,
		cfg.Password,
	)

	client, err := ent.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}

	return client
}

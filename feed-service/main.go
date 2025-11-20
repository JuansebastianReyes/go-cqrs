package main

import (
	"fmt"
	repository "go/cqrs/Repository"
	"go/cqrs/databese"
	"go/cqrs/events"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	PostgresDb       string `envconfig:"POSTGRES_DB" default:"postgres"`
	PostgresUser     string `envconfig:"POSTGRES_USER" default:"postgres"`
	PostgresPassword string `envconfig:"POSTGRES_PASSWORD" default:"postgres"`
	NastAddress      string `envconfig:"NAST_ADDRESS" default:"nats://events-cqrs-nats:4222"`
}

func newRouter() (router *mux.Router) {
	router = mux.NewRouter()
	router.HandleFunc("/feeds", createdFeedHandler).Methods(http.MethodPost)
	return
}

func main() {
	config := Config{}
	err := envconfig.Process("", &config)

	if err != nil {
		log.Fatalf("Error processing environment variables: %v", err)
	}

	addr := fmt.Sprintf("postgres://%s:%s@postgres/%s?sslmode=disable", config.PostgresUser, config.PostgresPassword, config.PostgresDb)
	repo, err := databese.NewPostgresRepository(addr)
	if err != nil {
		log.Fatalf("Error creating postgres repository: %v", err)
	}

	repository.SetRepository(repo)

	n, err := events.NewNats(fmt.Sprintf("nats://%s", config.NastAddress))
	if err != nil {
		log.Fatalf("Error creating nats connection: %v", err)
	}
	events.SetEventStore(n)

	defer events.Close()

	router := newRouter()
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatalf("Error starting router: %v", err)
	}
}

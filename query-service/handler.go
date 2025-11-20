package main

import (
	"context"
	"encoding/json"
	models "go/cqrs/Models"
	repository "go/cqrs/Repository"
	"go/cqrs/events"
	"go/cqrs/search"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func newRouter() (router *mux.Router) {
	router = mux.NewRouter()

	router.HandleFunc("/feeds", listenFeedsHandler).Methods(http.MethodGet)
	router.HandleFunc("/search", searchHandler).Methods(http.MethodGet)

	return
}

func onCreatedFeed(m events.CreatedFeedMessage) {
	feed := models.Feed{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
	}

	if err := search.IndexFeed(context.Background(), feed); err != nil {
		log.Fatalf("Error indexing feed: %v", err)
	}
}

func listenFeedsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var err error

	feeds, err := repository.ListFeeds(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(feeds); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var err error

	query := r.URL.Query().Get("q")
	if len(query) == 0 {
		http.Error(w, "query parameter is required", http.StatusBadRequest)
		return
	}

	feeds, err := search.SearchFeed(ctx, query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(feeds); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

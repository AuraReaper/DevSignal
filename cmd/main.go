package main

import (
	"log"
	"net/http"

	db "github.com/AuraReaper/dev_signal/internal/database"
	"github.com/AuraReaper/dev_signal/internal/handler"
	"github.com/AuraReaper/dev_signal/internal/repository"
	"github.com/AuraReaper/dev_signal/internal/router"
	"github.com/AuraReaper/dev_signal/internal/service"
)

func main() {
	db, err := db.NewDb("./databasse.db")
	if err != nil {
		log.Fatalf("unable to start database: %v", err)
	}
	defer db.Close()

	articleRepo := repository.NewArticleRepository(db)
	svc := service.NewService(articleRepo)
	h := handler.NewHandler(svc)
	router := router.NewRouter(h)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}

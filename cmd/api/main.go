package main

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/likeroge/hello/internal/handlers"
	"github.com/likeroge/hello/internal/repos"
	"github.com/likeroge/hello/internal/storage"
	"github.com/likeroge/hello/internal/utils"
	"github.com/likeroge/hello/internal/web"
)

type App struct {
	Server  *http.Server
	AppRepo *repos.AppRepo
}

func main() {

	utils.AddLogger()

	store, err := storage.Open("./file.db")
	if err != nil {
		fmt.Printf("err: %v\n", err)
	}
	defer store.Close()
	fmt.Println("DB Ready...")

	appRepo := repos.NewAppRepo(store.Db)

	pages := template.Must(template.ParseFS(web.Templates, "templates/*.html"))
	mainHandler := handlers.New(pages, appRepo)

	srv := &http.Server{
		Handler:      mainHandler.Routes(),
		Addr:         "localhost:5005",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	app := &App{
		Server:  srv,
		AppRepo: appRepo,
	}

	log.Println("Server started")

	if err := app.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server: %v", err)
	}
}

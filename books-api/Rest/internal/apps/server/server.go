package server

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/krisctl/books/internal/pkg/configs"
	"github.com/krisctl/books/internal/pkg/db"
	"github.com/krisctl/books/internal/pkg/repo"
	"github.com/krisctl/books/internal/pkg/service"
	"gorm.io/gorm"
)

type App struct {
	dbConn *gorm.DB
}

func NewApp() *App {
	return &App{}
}

func (a *App) Start() {
	appConfig, err := configs.ProvideAppConfig()
	if err != nil {
		log.Fatal(err)
	}
	dbConn, err := db.ProvideDBConn(&appConfig.DBConfig)
	if err != nil {
		log.Fatal(err)
	}
	a.dbConn = dbConn
	bookRepo := repo.GetNewBookRepository(dbConn)
	bookSrv := service.GetNewBookService(bookRepo)
	r := ProvideRouter(bookSrv)
	srv := http.Server{
		Addr:         fmt.Sprintf("%s:%d", appConfig.ServerConfig.Host, appConfig.ServerConfig.Port),
		Handler:      r,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}
	log.Println("Starting server")
	log.Fatal(srv.ListenAndServe())
}

func (a *App) Shutdown() {
	dbInstance, _ := a.dbConn.DB()
	_ = dbInstance.Close()
}

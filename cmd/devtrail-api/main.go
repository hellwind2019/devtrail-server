package main

import (
	"log"

	"github.com/hellwind2019/devtrail-server/db"
	"github.com/hellwind2019/devtrail-server/handler"
	"github.com/hellwind2019/devtrail-server/internal/storer"
	"github.com/hellwind2019/devtrail-server/server"
)

func main() {
	database, err := db.NewDatabase()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close()
	st := storer.NewSQLiteStorer(database.GetDB())
	srv := server.NewServer(st)
	hdl := handler.NewHandler(srv)
	handler.RegisterRoutes(hdl)
	handler.Start(":8080")

}

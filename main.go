package main

import (
	"net/http"

	"github.com/KetilJacobsen/golang-gin-web-development/config"
	"github.com/KetilJacobsen/golang-gin-web-development/db"
	"github.com/KetilJacobsen/golang-gin-web-development/router"
)

func main() {
	db.InitDB()
	handler := router.MountRoutes()

	server := &http.Server{
		Addr:    config.Config.AppPort, // Where to listen (":8080") <--- .env file
		Handler: handler,               // What to do with requests
	}

	//defer db.DB.Close(context.Background()) // unmount
	server.ListenAndServe() // Start server
}

package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/tarantino19/workoutpro/internal/app"
	"github.com/tarantino19/workoutpro/internal/routes"
)

// in go, folders are called packages
func main() {

	var port int
	flag.IntVar(&port, "port", 8080, "go backend server port")
	flag.Parse()
	// note* can also use os.getenv

	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}

	r := routes.SetupRoutes(app)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	app.Logger.Printf("Server is running on port: %v", server.Addr)
	err = server.ListenAndServe()

	if err != nil {
		app.Logger.Fatal(err)
	}
}

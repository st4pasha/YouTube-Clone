package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/st4pasha/YouTube-Clone/services/studio/internal/routes"
)

func main() {
	router := chi.NewRouter()

	routes.RegisterRoutes(router)

	if err := http.ListenAndServe(":8081", router); err != nil {
		fmt.Println("error -, ", err)
		return
	}
}

package main

import (
	"net/http"

	"github.com/st4pasha/YouTube-Clone/services/studio/internal/channel/handler"
)

func main(){
	router := handler.RegisterHandlers()

	if err := http.ListenAndServe(":8081", router); err != nil {
		return
	}
}
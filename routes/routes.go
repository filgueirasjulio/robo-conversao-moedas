package routes

import (
	"net/http"
	"robo-conversao-moedas/views"
)

func SetupRoutes() {
	http.HandleFunc("/", homeHandler)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	views.RenderView(w, "home")
}
package main

import (
	"log"
	"net/http"
	"robo-conversao-moedas/routes"
)

func main() {
	routes.SetupRoutes()
	log.Println("Servidor rodando na porta 8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
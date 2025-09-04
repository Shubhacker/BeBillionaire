package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Shubhacker/BeBillionaire/apis"
	"github.com/Shubhacker/BeBillionaire/database"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting billionaire server")

	err := godotenv.Load(".env")
	if err != nil {
		fmt.Println(err.Error(), "<- error env file load")
	}
	database.ConnectDB()
	r := apis.APIS()
	port := os.Getenv("PORT")

	l1 := "Server running on port : " + port
	log.Println(l1)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(r)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// https://preview--billionaire-asset-tracker-ui.lovable.app 			--Disabled for development from Origin
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// Handle preflight request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Proceed to the next handler
		next.ServeHTTP(w, r)
	})
}

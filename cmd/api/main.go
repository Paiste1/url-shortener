package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"shortUrlDb/internal/consts"
	"shortUrlDb/internal/database"
	"shortUrlDb/internal/transport/rest"
)

func main() {
	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		databaseUrl = consts.DataBaseUrl
	}
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = consts.ServerPort
	}

	log.Printf("Начинаем запуск сервера %s", serverPort)

	db, err := database.Connect(databaseUrl)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	log.Println("БД успешно подключена")

	queryDB := database.NewQueryDB(db)
	handler := rest.NewHandlers(queryDB)

	mux := http.NewServeMux()

	mux.HandleFunc("/", methodHandler(handler.CreateShortUrl, "POST"))
	mux.HandleFunc(fmt.Sprintf("/{%s}", consts.ShortUrl), methodHandler(handler.GetShortUrl, "GET"))

	if err := http.ListenAndServe(":"+serverPort, mux); err != nil {
		fmt.Println(err.Error())
	}
}

func methodHandler(HandlerFunc http.HandlerFunc, allowedMethod string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != allowedMethod {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
		HandlerFunc(w, r)
	}
}

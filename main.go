package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file... " + err.Error())
	}
}

func main() {
	port := os.Getenv("PORT")
	cdnURL := os.Getenv("CDN_URL")
	address := os.Getenv("ADDRESS")
	environment := os.Getenv("ENVIRONMENT")

	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./dist/assets"))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./dist/static"))))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			CDNURL string
			ENVIRONMENT string
		}{
			CDNURL: cdnURL,
			ENVIRONMENT: environment,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/privacy", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/privacy.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/shop/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/shop.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			CDNURL string
			ENVIRONMENT string
		}{
			CDNURL: cdnURL,
			ENVIRONMENT: environment,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/shop", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/shop.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			CDNURL string
			ENVIRONMENT string
		}{
			CDNURL: cdnURL,
			ENVIRONMENT: environment,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Println(string(body))
	})

	log.Printf("Starting server on http://%s:%s\n", address, port)
	err := http.ListenAndServe(address+":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

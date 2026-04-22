package main

import (
	"compress/gzip"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file... " + err.Error())
	}
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer func() {
			err := gz.Close()
			if err != nil {
				log.Println("Error closing gzip writer:", err)
			}
		}()
		gzw := gzipResponseWriter{Writer: gz, ResponseWriter: w}
		next.ServeHTTP(gzw, r)
	})
}

func main() {
	port := os.Getenv("PORT")
	cdnURL := os.Getenv("CDN_URL")
	address := os.Getenv("ADDRESS")
	environment := os.Getenv("ENVIRONMENT")

	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("./dist/assets"))))
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./dist/static"))))
	
	http.HandleFunc("/robots.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./dist/static/robots.txt")
	})

	http.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./dist/static/sitemap.xml")
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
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
			return
		}
	})

	http.HandleFunc("/shop/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/shop.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/shop", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/shop.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/about-us", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/about-us.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/sustainability", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/sustainability.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/custom-printed", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/custom-printed.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/samples", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/samples.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/category/news", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/news.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/contact-us", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("./dist/src/pages/contact-us.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := struct {
			CDNURL      string
			ENVIRONMENT string
		}{
			CDNURL:      cdnURL,
			ENVIRONMENT: environment,
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Println(string(body))
	})
	handler := gzipMiddleware(http.DefaultServeMux)
	log.Printf("Starting server on http://%s:%s\n", address, port)
	err := http.ListenAndServe(address+":"+port, handler)
	if err != nil {
		log.Fatal(err)
	}
}

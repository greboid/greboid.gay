package main

import (
	"context"
	"fmt"
	"html/template"
	"io/ioutil"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/csmith/envflag/v2"
	"github.com/csmith/slogflags"
)

var templates = template.Must(template.ParseFiles(
	"./templates/main.css",
	"./templates/index.html",
))

var images []string

func main() {
	envflag.Parse()
	slogflags.Logger(slogflags.WithSetDefault(true))
	rand.Seed(time.Now().Unix())
	getImages()
	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/css", cssHandler)
	mux.Handle("/images/", checkWebP(http.FileServer(http.Dir("./"))))

	slog.Info("Starting server")
	server := http.Server{
		Addr:    ":8080",
		Handler: requestLogger(mux),
	}
	go func() {
		_ = server.ListenAndServe()
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, os.Kill)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Unable to shutdown", "error", err)
		os.Exit(1)
	}
	slog.Info("Finishing server")
}

func requestLogger(targetMux http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetMux.ServeHTTP(w, r)
		requesterIP := r.RemoteAddr
		slog.Info("Request", "remote", requesterIP, "method", r.Method, "uri", r.RequestURI)
	})
}

func checkWebP(fn http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if webp := strings.Contains(req.Header.Get("Accept"), "image/webp"); webp {
			webp := req.URL.Path + ".webp"
			_, err := os.Stat(fmt.Sprintf("./%s", webp))
			if err == nil {
				req.URL.Path = webp
			}
		}
		fn.ServeHTTP(rw, req)
	})
}

func getImages() {
	files, err := ioutil.ReadDir("./images")
	if err != nil {
		slog.Error("Unable to read images", "error", err)
		os.Exit(1)
	}
	for _, f := range files {
		images = append(images, f.Name())
	}
}

func cssHandler(writer http.ResponseWriter, _ *http.Request) {
	writer.Header().Set("Content-Type", "text/css; charset=utf-8")
	err := templates.ExecuteTemplate(writer, "main.css", images[rand.Intn(len(images))])
	if err != nil {
		slog.Error("Unable to execute template", "error", err)
		writer.WriteHeader(http.StatusInternalServerError)
		return
	}
}

func indexHandler(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path == "/" {
		err := templates.ExecuteTemplate(writer, "index.html", "")
		if err != nil {
			slog.Error("Unable to execute template", "error", err)
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
	} else {
		writer.WriteHeader(http.StatusNotFound)
	}
}

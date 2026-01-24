package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/html")

	http.ServeFile(w, r, "./index.html")
}

func Upload(log *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/html")

		file, fileinfo, err := r.FormFile("myFile")
		if writeError(w, err) {

			return
		}

		defer file.Close()

		data, err := io.ReadAll(file)
		if writeError(w, err) {

			return
		}

		filename := fmt.Sprintf("%s.%s", time.Now().UTC().String(), filepath.Ext(fileinfo.Filename))

		tempFile, err := os.CreateTemp("", filename)
		if writeError(w, err) {

			return
		}

		defer tempFile.Close()

		str := service.Transform(string(data))

		data = []byte(str)

		size, err := tempFile.Write(data)
		if writeError(w, err) {

			return
		}

		log.Printf("Successful write %d bytes", size)

		if _, err := w.Write(data); writeError(w, err) {

			return
		}
	}
}

func writeError(w http.ResponseWriter, err error) bool {
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(err)

		return true
	}

	return false
}

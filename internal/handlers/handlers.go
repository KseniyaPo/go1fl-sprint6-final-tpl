package handlers

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func Home(w http.ResponseWriter, r *http.Request) {
	file, err := os.Open("index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println(err)

		return
	}
	defer file.Close()

	w.Header().Add("Content-Type", "text/html")
	bufio.NewWriter(w).ReadFrom(file)
}

func Upload(log *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		file, fileinfo, err := r.FormFile("myFile")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Println(err)

			return
		}
		defer file.Close()

		scan := bufio.NewScanner(file)

		for scan.Scan() {
			text := service.Transform(scan.Text())

			file, err := os.CreateTemp("", fmt.Sprintf("%s.%s", time.Now().UTC().String(), filepath.Ext(fileinfo.Filename)))
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Println(err)

				return
			}
			defer file.Close()

			data := []byte(text)

			size, err := file.Write(data)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Println(err)

				return
			}

			log.Printf("Successful write %d bytes", size)

			w.Write(data)
		}
	}
}

package main

import (
	"log"
	"net/http"

	"github.com/ShashankRaoCoding/kumo/structs/server"
)

func main() {
	s, err := server.New("127.0.0.1:0") // any free local port
	if err != nil {
		log.Fatal(err)
	}
	s.Handle("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("kumo\n"))
	})
	log.Println(s.URL())
	if err := s.Start(); err != nil {
		log.Fatal(err)
	}
}

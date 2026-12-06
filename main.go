package main

import (
	"log"

	"github.com/ShashankRaoCoding/kumo/structs/server"
)

func main() {
	s, err := server.New("127.0.0.1:0")
	if err != nil {
		log.Println(err.Error())
		return
	}
	log.Println(s.URL())

	err = s.Start()
	if err == nil {
		return
	}
	log.Println(err.Error())
}

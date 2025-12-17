package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// http.Server Struct
// type Server struct {
// 	Addr string
// 	Handler Handler
// 	ReadTimeout time.Duration
// 	WriteTimeout time.Duration
// 	MaxHeaderBytes int
// 	TLSConfig *tls.Config
// 	TLSNextProto map[string]func(*Server, *tls.Conn, Handler)
// 	ConnState func(net.Conn, ConnState)
// 	ErrorLog *log.Logger
// }

func messageHandler3(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Go Web Development Using Functions as Handlers")
}

func serverStruct() {
	// Here DefaultServeMux is used which is an instance of ServeMux
	http.HandleFunc("/welcome", messageHandler3)

	server := &http.Server{
		Addr: ":8080",
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	log.Println("Listening...")
	server.ListenAndServe()
}
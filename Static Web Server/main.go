package main

import (
	"fmt"
	"log"
	"net/http"
)

type messageHandler struct{
	message string
}

func (m *messageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, m.message)
}

func messageHandler1(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Go Web Development Using Functions as Handlers")
}

func messageHandler2(message string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, message)
	})
}

func main() {
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("public"))
	mux.Handle("/about", fs)

	mh1 := &messageHandler{"Welcome to Go Web Development by Creating Custom Handlers"}
	mux.Handle("/welcome", mh1)

	mh2 := &messageHandler{"net/http is awesome by Creating Custom Handlers"}
	mux.Handle("/message", mh2)
	// The second argument of the ListenAndServe function is an http.Handler, but a ServeMux object was passed. The ServeMux type also has a ServeHTTP method, which means that it satisfies the http.Handler interface so that a ServeMux object can be passed as a second argument for the ListenAndServe function. Keep in mind that an instance of a ServeMux is an implementation of the http.Handler interface. If you pass nil as the second argument for ListenAndServe, a DefaultServeMux will be used for the http.Handler. DefaultServeMux is an instance of ServeMux, so it is also a handler.

	mh3 := http.HandlerFunc(messageHandler1)
	mux.Handle("/welcome1", mh3)

	mux.Handle("/welcome2", messageHandler2("Welcome to Go Web Development from messageHandler2"))
	mux.Handle("/message2", messageHandler2("net/http is awesome from messageHandler2"))

	log.Println("Listening...")
	http.ListenAndServe(":8080", mux)
}
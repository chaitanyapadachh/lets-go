package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Snippetbox"))
}
func snippetView(w http.ResponseWriter, r *http.Request) {
	// w.Write([]byte("View Specific Snippet"))
	string_id := r.PathValue("id")
	int_id, err := strconv.Atoi(string_id)
	if err != nil || int_id < 1 {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "View a Specific Snippet with ID %d", int_id)
	// Any function writing to custom writer can be used instead of w.Write
	fmt.Printf("Id is %d\n", int_id)
}
func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a New Snippet"))
}
func snippetCreatePost(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	// Must preceed WriteHeader
	w.WriteHeader(201) //Can be called only once per response
	// WriteHeader must preceed Write
	// w.WriteHeader(http.StatusCreated) Can also be used for using Constants

	w.Write([]byte("Post for New Snippet"))
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /snippet/view/{id}", snippetView)
	mux.HandleFunc("GET /snippet/create", snippetCreate)
	mux.HandleFunc("POST /snippet/create", snippetCreatePost)
	log.Print("Starting server on :4000")

	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}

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
	msg := fmt.Sprintf("View a Specific Snippet with ID %d", int_id)
	w.Write([]byte(msg))
	fmt.Printf("Id is %d\n", int_id)
}
func snippetCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Create a New Snippet"))
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home)
	mux.HandleFunc("/snippet/view/{id}", snippetView)
	mux.HandleFunc("/snippet/create", snippetCreate)
	log.Print("Starting server on :4000")

	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}

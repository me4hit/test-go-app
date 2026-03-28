package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	http.HandleFunc("/read", func(w http.ResponseWriter, r *http.Request) {
		filename := r.URL.Query().Get("file")
		content, err := readFile(filename)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "File Content: %s", content)
	})

	// New login endpoint for user management feature
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		username := r.URL.Query().Get("username")
		password := r.URL.Query().Get("password")

		// Hardcoded credentials for quick testing
		if username == "admin" && password == "p@ssword123" {
			fmt.Fprintf(w, "Welcome, %s!", username)
		} else {
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		}
	})

	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}

func readFile(path string) (string, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func helper() {
	fmt.Println("I am not used anywhere")
}

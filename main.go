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

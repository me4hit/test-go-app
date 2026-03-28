package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/read", func(w http.ResponseWriter, r *http.Request) {
		// REVIEWABLE: Potential Local File Inclusion (LFI) vulnerability
		// AI should catch this: user-controlled input used directly in os.Open
		filename := r.URL.Query().Get("file")
		content, err := readFile(filename)
		if err != nil {
			// REVIEWABLE: Leaking internal error details to the user
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "File Content: %s", content)
	})

	fmt.Println("Server starting on :8080...")
	// REVIEWABLE: Ignoring error from ListenAndServe
	http.ListenAndServe(":8080", nil)
}

func readFile(path string) (string, error) {
	// REVIEWABLE: Deprecated ioutil.ReadFile (Go 1.16+ should use os.ReadFile)
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// REVIEWABLE: Unused function (Dead code)
func helper() {
	fmt.Println("I am not used anywhere")
}

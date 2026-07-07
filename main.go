package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "go-stdlib-nethttp up on :%s\n", port)
	})
	fmt.Println("Listening on :" + port)
	http.ListenAndServe(":"+port, nil)
}

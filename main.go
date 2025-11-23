package main

import (
	"fmt"
	"net/http"
)

func main() {
	const PORT string = ":8080"

	http.HandleFunc("/", handle)

	fmt.Println("Listening on port 8080")
	http.ListenAndServe(PORT, nil)
}

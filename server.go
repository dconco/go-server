package main

import (
	"encoding/json"
	"net/http"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Status struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    User   `json:"data"`
}

func handle(response http.ResponseWriter, request *http.Request) {
	status := Status{
		Status: 200,
		Message: "Information received successfully",
		Data: User{
			Name: "John Doe",
			Age:  30,
		},
	}

	jsonData, _ := json.Marshal(status)

	response.Write(jsonData)
}

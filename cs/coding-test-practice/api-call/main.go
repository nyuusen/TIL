package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	fmt.Println("start.")

	user := User{
		Name:  "bob",
		Email: "bob@example.com",
	}

	userBytes, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("json.Marshal Error: %v", err)
		os.Exit(1)
	}

	const url = "https://jsonplaceholder.typicode.com/posts"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(userBytes))
	req.Header.Set("Content-Type", "application/json")

}

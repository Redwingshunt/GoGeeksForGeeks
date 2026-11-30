package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

func main() {
	p := Person{
		Name:    "john",
		Address: "123st",
	}

	data, err := json.Marshal(p)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(string(data))
}

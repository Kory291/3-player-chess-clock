package main

import (
	"fmt"
	"net/http"
	"encoding/json"
)

type PlayerTime struct {
	Name string
	RemainingTime uint16
}

type PlayerTimes struct {
	PlayerTimes []PlayerTime
}

func hello(w http.ResponseWriter, req *http.Request) {

	fmt.Fprintf(w, "hello\n")

}

func getPlayertimes(w http.ResponseWriter, req *http.Request) {
	
	var playerTimes PlayerTimes

	playerTimes = append(playerTimes.PlayerTimes, PlayerTime("Ada", 60))

	result, err := json.Marshal(playerTimes)
	if err != nil {
		return nil
	}
	fmt.Fprintf(w, result)

}


func main() {

	http.HandleFunc("/hello", hello)

	http.ListenAndServe(":8090", nil)

}

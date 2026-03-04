package main

import (
	"net/http"
)

var appData *AppData

func Routes(data *AppData) {
	appdata = data
	http.HandleFunc("/", Homehandle)
	http.HandleFunc("/artist", Artisthandle)
	http.HandleFunc("/search", Searcher)
}

func StartServer(port string) error {
	return http.ListenAndServe(port, nil)
}
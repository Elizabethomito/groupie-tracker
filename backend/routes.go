package main

import (
	"net/http"
)

var appData *AppData

func Routes(data *AppData) {
	appData = data
	http.HandleFunc("/", Homehandle)
	http.HandleFunc("/artist", Artisthandle)
	http.HandleFunc("/search", Searcher)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
}

func StartServer(port string) error {
	return http.ListenAndServe(port, nil)
}
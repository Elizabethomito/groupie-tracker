package main

import (
	"encoding/json"
    "fmt"
    "net/http"
    "log"
)

func main (){
	artists,err := fetchArtists()
	if err != nil {
		log.Fatal("Failed to fetch artist : ", err)
	}
	if len(artists) > 0 {
		fmt.Printf("Artist: %s\n", artists[0].Name)
		fmt.Printf("Artist: %v\n", artists[0].Members)
	}

}
func  fetchArtists() ([]Artist,error){
	fArt,err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil,err
	}
	defer fArt.Body.Close()
	var artists []Artist
	err = json.NewDecoder(fArt.Body).Decode(&artists)
    return artists, err
}
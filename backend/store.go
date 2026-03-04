package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

const baseURL = "https://groupietrackers.herokuapp.com/api"

func fetchArtists() ([]Artist, error) { //returns a slice of artist,from the artist struct and any error
	fetched, err := http.Get(baseURL + "/artists")
	if err != nil {
		return nil,fmt.Errorf("failed to fetch artist: %v",err)
	}
	defer fetched.Body.Close() //fetches data & close once its done reading
	var artists []Artist   
	err = json.NewDecoder(fetched.Body).Decode(&artists)
	if err != nil {
		return nil, fmt.Errorf("failed to decode artist: %v", err)
	}
	return artists,nil

}

func fetchDates()([]Date,error){
	fetched,err := http.Get(baseURL + "/dates")
	if err != nil {
		return nil,err
	}
	defer fetched.Body.Close()
	var dates []Date
	err = json.NewDecoder(fetched.Body).Decode(&dates)
	return dates, err

}

func fetchLocations()([]Location,error){
	fetched,err := http.Get(baseURL + "/locations")
	if err != nil {
		return nil,err
	}
	defer fetched.Body.Close()
	var locations []Location
	err = json.NewDecoder(fetched.Body).Decode(&locations)
	return locations, err

}

func fetchRelations() ([]Relation, error) {
    fetched, err := http.Get(baseURL + "/relation")
    if err != nil {
        return nil, err
    }
    defer fetched.Body.Close()
    
    var relations []Relation
    err = json.NewDecoder(fetched.Body).Decode(&relations)
    return relations, err
}

func loadAllData() (*AppData,error) { //pointer to data structure,efficient that copying actual data
	data := &AppData{
		ArtistMap: make(map[int]*ArtistDetail),
	}

	artists, err := fetchArtists() // gets artist from API
    if err != nil { 
        return nil, err
    }
    data.Artists = artists //store in the Appdats struct

	locations, err := fetchLocations()
    if err != nil {
        return nil, err
    }
    data.Locations = locations

	dates, err := fetchDates()
    if err != nil {
        return nil, err
    }
    data.Dates = dates

	relations, err := fetchRelations()
if err != nil {
    return nil, err
}
data.Relations = relations

	data.linkData() //fills the artist map

	return data, nil
}

func (d *AppData) linkData() { //method attached to *AppData
	locationMap := make(map[int][]string)
	for _, loc := range d.Locations {
        locationMap[loc.ID] = loc.Locations
    }

	dateMap := make(map[int][]string)
    for _, date := range d.Dates {
        dateMap[date.ID] = date.Dates
    }

	relationMap := make(map[int]map[string][]string)
    for _, rel := range d.Relations {
        relationMap[rel.ID] = rel.DatesLocations
    }

	for _, artist := range d.Artists {
		complete := &ArtistDetail{
            Artist:       artist,
            Locations:    locationMap[artist.ID],
            ConcertDates: dateMap[artist.ID],
            Relations:    relationMap[artist.ID],
        }
		d.ArtistMap[artist.ID] = complete
	}
}
package main

import (
	// "encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

// homepage
func Homehandle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { //exactly homepage,if anything else,404
		http.NotFound(w, r)
		return
	}
	artists := make([]*ArtistDetail, 0, len(appData.ArtistMap))
	for _, artist := range appData.ArtistMap {
		artists = append(artists, artist)
	}
	tmpl := template.Must(template.ParseFiles("frontend/templates/index.html")) //replace with frontend path to homepage
	tmpl.Execute(w, artists)

}

// artistr
func Artisthandle(w http.ResponseWriter, r *http.Request) {
	idSr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idSr)
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}
	artist, exists := appData.ArtistMap[id] //look uo artist in the map using id
	if !exists {
		http.NotFound(w, r)
		return
	}/ MEMBERS FILTER
		if members != 0 {
			if len(artist.Members) != members {
			continue
			}
	tmpl := template.Must(template.ParseFiles("frontend/templates/artist.html"))
	tmpl.Execute(w, artist)

}
func Searcher(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := strings.ToLower(strings.TrimSpace(r.FormValue("Search")))
	location := strings.ToLower(strings.TrimSpace(r.FormValue("location")))

	creationFrom, _ := strconv.Atoi(r.FormValue("creationFrom"))
	creationTo, _ := strconv.Atoi(r.FormValue("creationTo"))

	albumFrom, _ := strconv.Atoi(r.FormValue("albumFrom"))
	albumTo, _ := strconv.Atoi(r.FormValue("albumTo"))

	members, _ := strconv.Atoi(r.FormValue("members"))

	results := []*ArtistDetail{}

	for _, artist := range appData.ArtistMap {

		//  SEARCH FILTER
		if query != "" {
			match := strings.Contains(strings.ToLower(artist.Name), query)

			if !match {
				for _, member := range artist.Members {
					if strings.Contains(strings.ToLower(member), query) {
						match = true
						break
					}
				}
			}

			if !match {
				continue
			}
		}

		//CREATION DATE FILTER
		if creationFrom != 0 && artist.CreationDate < creationFrom {
			continue
		}
		if creationTo != 0 && artist.CreationDate > creationTo {
			continue
		}

		//FIRST ALBUM FILTER
		if albumFrom != 0 || albumTo != 0 {

			parts := strings.Split(artist.FirstAlbum, "-")
			albumYear, _ := strconv.Atoi(parts[len(parts)-1])

			if albumFrom != 0 && albumYear < albumFrom {
				continue
			}

			if albumTo != 0 && albumYear > albumTo {
				continue
			}
		}

		// MEMBERS FILTER
		if members != 0 {
			if len(artist.Members) != members {
			continue
			}
		}

		// LOCATION FILTER
		// if location != "" {
		// 	found := false
		// 	for _, loc := range artist.Locations {
		// 		if strings.Contains(strings.ToLower(loc), location) {
		// 			found = true
		// 			break
		// 		}
		// 	}

		// 	if !found {
		// 		continue
		// 	}
		// }
		// LOCATION FILTER - SIMPLER VERSION
if location != "" {
    found := false
    
    // Clean the search term
    searchClean := strings.ToLower(location)
    searchClean = strings.ReplaceAll(searchClean, ",", " ")
    searchClean = strings.ReplaceAll(searchClean, "-", " ")
    searchClean = strings.ReplaceAll(searchClean, "_", " ")
    
    for _, loc := range artist.Locations {
        // Clean the location
        locClean := strings.ToLower(loc)
        locClean = strings.ReplaceAll(locClean, "-", " ")
        locClean = strings.ReplaceAll(locClean, "_", " ")
        locClean = strings.ReplaceAll(locClean, ",", " ")
        
        // Check if cleaned location contains cleaned search
        if strings.Contains(locClean, searchClean) {
            found = true
            break
        }
        
        // Also try matching word by word
        searchWords := strings.Fields(searchClean)
        allWordsMatch := true
        for _, word := range searchWords {
            if !strings.Contains(locClean, word) {
                allWordsMatch = false
                break
            }
        }
        if allWordsMatch {
            found = true
            break
        }
    }
    
    if !found {
        continue
    }
}

		results = append(results, artist)
	}

	tmpl := template.Must(template.ParseFiles("frontend/templates/index.html"))
	tmpl.Execute(w, results)
}

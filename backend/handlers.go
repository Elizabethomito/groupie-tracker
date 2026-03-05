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
	}
	tmpl := template.Must(template.ParseFiles("frontend/templates/artist.html"))
	tmpl.Execute(w, artist)

}

// // for searching
// func Searcher(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
// 		return
// 	}
// 	query := strings.ToLower(strings.TrimSpace(r.FormValue("Search")))
// 	if query == "" {
// 		json.NewEncoder(w).Encode([]*ArtistDetail{})
// 		return
// 	}
// 	results := []*ArtistDetail{}
// 	for _, artist := range appData.ArtistMap {
// 		if strings.Contains(strings.ToLower(artist.Name), query) {
// 			results = append(results, artist)
// 			continue
// 			//search artist name
// 		}

// 		for _, member := range artist.Members {
// 			if strings.Contains(strings.ToLower(member), query) {
// 				results = append(results, artist)
// 				break
// 				//if no artist,search within members
// 			}
// 		}
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(results)

// }







func Searcher(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    query := strings.ToLower(strings.TrimSpace(r.FormValue("Search")))
    
    // If empty, just show all artists
    var results []*ArtistDetail
    if query == "" {
        results = make([]*ArtistDetail, 0, len(appData.ArtistMap))
        for _, artist := range appData.ArtistMap {
            results = append(results, artist)
        }
    } else {
        results = []*ArtistDetail{}
        for _, artist := range appData.ArtistMap {
            if strings.Contains(strings.ToLower(artist.Name), query) {
                results = append(results, artist)
                continue
            }
            for _, member := range artist.Members {
                if strings.Contains(strings.ToLower(member), query) {
                    results = append(results, artist)
                    break
                }
            }
        }
    }

    // Render the same index.html template but with search results
    tmpl := template.Must(template.ParseFiles("frontend/templates/index.html"))
    tmpl.Execute(w, results)
}

//once frontend is done,change paths.

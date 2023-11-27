// getters.go
package getters

import (
	s "gp/structure"
	"os"
	"strconv"
	"strings"
)

// Importez les packages nécessaires

func PerformSearch(query string) ([]s.SearchResult, error) {
	var searchResults []s.SearchResult

	// Supposons que vos données soient stockées dans une variable globale appelée "objetMap"

	// Recherche dans les noms d'artistes
	artists, err := GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		os.Exit(0)
	}
	for i := 0; i < len(artists); i++  {
		if containsIgnoreCase(artists[i].Name, query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})

		}
		if containsIgnoreCase(strconv.Itoa(artist.CreationDate), query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			break
		}
		if containsIgnoreCase(artist.FirstAlbum, query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			break
		}

		//Ajoutez d'autres logiques de recherche pour les membres, emplacements, etc.
		for i := 0; i < len(artist.Members); i++ {
			if containsIgnoreCase(artist.Members[i], query) {
				searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
				i = len(artist.Members)
				break
			}
		}

		location, err := GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(artist.Id))
		if err == nil {
			for i := 0; i < len(location.Locations); i++ {
				if containsIgnoreCase(location.Locations[i], query) {
					searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: location.Locations})
					i = len(location.Locations)
					break
				}
			}
		}

		/* 		// Recherche dans les concerts
		   		concert, err := GetDate("https://groupietrackers.herokuapp.com/api/dates/" + strconv.Itoa(artist.Id))
		   		if err == nil {
		   			for _, date := range concert.Dates {
		   				if containsIgnoreCase(date, query) {
		   					searchResults = append(searchResults, s.SearchResult{Name: date, Type: "Concert"})
		   				}
		   			}
		   		}  */

	}

	// Ajoutez d'autres logiques de recherche pour les emplacements, dates, etc.

	return searchResults, nil
}

func containsIgnoreCase(s, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}

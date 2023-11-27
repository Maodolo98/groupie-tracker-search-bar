// getters.go
package getters

import (
	"fmt"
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
	for _, artist := range artists {
		if containsIgnoreCase(artist.Name, query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})

		}
		if containsIgnoreCase(strconv.Itoa(artist.CreationDate), query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})

		}
		if containsIgnoreCase(artist.FirstAlbum, query) {
			searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})

		}

		//Ajoutez d'autres logiques de recherche pour les membres, emplacements, etc.
		for _, member := range artist.Members  {
			if containsIgnoreCase(member, query) {
				searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			}
		}

		location, err := GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(artist.Id))
		if err == nil {
			for i := 0; i < len(location.Locations); i++ {
				if containsIgnoreCase(location.Locations[i], query) {
					searchResults = append(searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: location.Locations})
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
	fmt.Println(searchResults)

	return searchResults, nil
}

func containsIgnoreCase(s, query string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(query))
}

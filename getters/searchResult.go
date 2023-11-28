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
		fmt.Println(err.Error())
		os.Exit(0)
	}
	for _, artist := range artists {
		if containsIgnoreCase(artist.Name, query) {
			addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			fmt.Println(1)
		}

		if containsIgnoreCase(strconv.Itoa(artist.CreationDate), query) {
			addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			fmt.Println(2)
		}
		if containsIgnoreCase(artist.FirstAlbum, query) {
			addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
			fmt.Println(3)
		}

		//Ajoutez d'autres logiques de recherche pour les membres, emplacements, etc.
		for _, member := range artist.Members {
			if containsIgnoreCase(member, query) {
				addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members})
				fmt.Println(4)
			}
		}

		location, err := GetLocation("https://groupietrackers.herokuapp.com/api/locations/" + strconv.Itoa(artist.Id))
		if err == nil {
			for i := 0; i < len(location.Locations); i++ {
				if containsIgnoreCase(location.Locations[i], query) {
					addResult(&searchResults, s.SearchResult{Name: artist.Name, Image: artist.Image, CreationDate: artist.CreationDate, FirstAlbum: artist.FirstAlbum, Members: artist.Members, Loc: location.Locations})
					fmt.Println(5)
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
func addResult(results *[]s.SearchResult, result s.SearchResult) {
	for _, existingResult := range *results {
		if existingResult.Name == result.Name {
			return
		}
	}

	*results = append(*results, result)
}

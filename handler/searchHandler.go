// handlers.go
package handler

import (
	"gp/getters"
	"html/template"
	"net/http"
)

// Importez les packages nécessaires

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	searchTerm := r.URL.Query().Get("q")
	if searchTerm == ""{
		seachvHandler(w, r)
		return
	}
	searchResults, err := getters.PerformSearch(searchTerm)
	if err != nil {
		http.Error(w, "Erreur lors de la recherche", http.StatusInternalServerError)
		return
	}
	if len(searchResults) == 0 {
		seachvHandler(w, r)
		return
	}

	// Utilisez un modèle HTML pour afficher les résultats de la recherche
	tmpl, err := template.ParseFiles("./templeteHtml/search_results.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de laaa réponse", http.StatusInternalServerError)
		return
	}

	// Affichez les résultats dans la réponse HTML
	if err := tmpl.Execute(w, searchResults); err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}

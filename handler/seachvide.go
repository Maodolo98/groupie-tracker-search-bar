package handler

import (
	"html/template"
	"net/http"
)

func seachvHandler(w http.ResponseWriter, r *http.Request) {
	// Compiler le modèle HTML
	t, err := template.ParseFiles("templeteHtml/searchvide.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de", http.StatusInternalServerError)
		return
	}
	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, r); err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}

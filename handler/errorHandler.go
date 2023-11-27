package handler

import (
	s "gp/structure"
	"html/template"
	"net/http"
)

func ErrorHandler(w http.ResponseWriter, r *http.Request, d s.Data) {
	// Compiler le modèle HTML
	t, err := template.ParseFiles("templeteHtml/error.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de", http.StatusInternalServerError)
		return
	}
	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, d); err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}

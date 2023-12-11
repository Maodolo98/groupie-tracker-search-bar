package handler

import (
	t "gp/getters"
	m "gp/structure"
	"html/template"
	"net/http"
)

var objetMap map[string][]m.Artist

func HomePageHandler(w http.ResponseWriter, r *http.Request) {

	d := m.Data{}
	if r.Method != http.MethodGet {
		d.ErrorNum = 405
		d.ErrorText = "Method Not Allowed"
		w.WriteHeader(d.ErrorNum)
		ErrorHandler(w, r, d)
		return
	}
	if r.URL.Path != "/" {
		d.ErrorNum = 404
		d.ErrorText = "Page Not Found"
		w.WriteHeader(404)
		ErrorHandler(w, r, d)
		return
	}
	// Endpoint pour obtenir les artistes depuis l'API
	artists, err := t.GetArtiste("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	// Utilisez un modèle HTML pour afficher les données des artistes
	tmpl, err := template.ParseFiles("./templeteHtml/index.html")

	if err != nil {
		d.ErrorNum = 500
		d.ErrorText = "internal server error"
		w.WriteHeader(500)
		ErrorHandler(w, r, d)
		return
	}
	objetMap = map[string][]m.Artist{
		"Artistes": artists,
	}
	// Affichez les données des artistes dans la réponse HTML
	if err := tmpl.Execute(w, objetMap); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

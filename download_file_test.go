package web

import (
	"testing"
	"net/http"
	"fmt"
)

func DownloadFile(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")
	if fileName == "" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, "Bad Request")
		return
		// fungsi biar berhenti
	}
	
	w.Header().Add("Content-Disposition", "attachment; filename=\""+fileName+"\"")

	http.ServeFile(w, r, "./resources/"+fileName)
	
}

func TestDownloadFileServer(t *testing.T){
	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: http.HandlerFunc(DownloadFile),
	}

		err := server.ListenAndServe()
		if err != nil { panic(err) }
}
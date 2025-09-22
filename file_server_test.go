package web

import (
"net/http"
"testing"
"embed"
"io/fs"
)


// file server

func TestFileServer(t *testing.T) {
	directory := http.Dir("./resources")
	fileServer := http.FileServer(directory)
	
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix( "/static" ,fileServer))
	
	server := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}
	
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
	
}

// nah itu misal jalankan dan jalankan /static/name_file ini akan not found itu terjadi karena file servernya mencari di /resources/static/name_filenya, nah karena direktori itu tidak ditemukan akan mengembalikan not found
// solusinya adalah hilangin /static nya itu


//go:embed resources/*
var resources embed.FS


func TestFileServerGolangEmbed (t *testing.T) {

	//ini untuk masuk di sub direktorinya
	directory, _ := fs.Sub(resources, "resources")
	
	fileServer := http.FileServer(http.FS(directory))
	
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))
	
	server := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}
	
	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}
}


// golang embed diperlukan disini unutk distribution file filenya
// nah ini juga akan membuat hasilnya 404 lagi jika diakses, karena embed nama_foldernya itu ikut jadi name_resourcenya
// misal resources/index.js ini yang diakses adalah /static/resources/index.js caranya dapatkan sub direktorinya saja dengan fs.Sub()




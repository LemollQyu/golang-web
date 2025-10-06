package web

import (
	"net/http"
	"testing"
	"os"
	"io"
	"net/http/httptest"
	_ "embed"
	"fmt"
	"bytes"
	"mime/multipart"

)

func UploadFile(w http.ResponseWriter, r *http.Request) {
    MyTemplates.ExecuteTemplate(w, "upload.form.gohtml", nil)
}

func Upload(w http.ResponseWriter, r *http.Request){
	// r.ParseMultipartForm(32 << 20)
	file, fileHeader, err := r.FormFile("file")
	if err != nil {panic(err)}
	fileDestination, err := os.Create("./resources/" + fileHeader.Filename )
	if err != nil {panic(err)}
	
	_, err = io.Copy(fileDestination, file)
	if err != nil {panic(err)}
	
	name := r.PostFormValue("name")
	MyTemplates.ExecuteTemplate(w, "upload.success.gohtml", map[string]interface{}{
		"Name": name,
		"File": "/static/" + fileHeader.Filename,
	})
	
}


func TestUploadFileServer(t *testing.T){

	mux := http.NewServeMux()
	mux.HandleFunc("/", UploadFile)
	mux.HandleFunc("/upload", Upload)
	mux.Handle("/static/", http.StripPrefix("/static", http.FileServer(http.Dir("./resources"))))
	

	server := http.Server{
		Addr: "localhost:8080",
		Handler: mux,
	}

		err := server.ListenAndServe()
		if err != nil { panic(err) }
}

//go:embed resources/5c4d1547-d71b-448b-87ad-847aa86f321a.jpg
var UploadFileTest []byte

   func TestUploadFileTesting(t *testing.T) {
   
	   //baut file
	   body := new(bytes.Buffer)
	   writer := multipart.NewWriter(body)
	   writer.WriteField("name", "Maharani")
	   
	   file, _ := writer.CreateFormFile("file", "NewGambar.jpg")
	   file.Write(UploadFileTest)
	   writer.Close()
   
	cord := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "http://localhost:8080/upload", body)
	
	req.Header.Set("Content-Type", writer.FormDataContentType())

	
	Upload(cord, req)
	
	response := cord.Result()
	bodyResponse, _ := io.ReadAll(response.Body)
	fmt.Println(string(bodyResponse))
   }




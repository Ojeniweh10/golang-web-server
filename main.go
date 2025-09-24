package main

import (
	"fmt"
	"log"
	"net/http"
)

func formHandler(w http.ResponseWriter, r * http.Request){
	if r.URL.Path != "/form"{
		http.Error(w, "error 404 not found", http.StatusNotFound)
		return
	}
	if r.Method != "POST"{
		http.Error(w, "method is not found", http.StatusNotFound)
		return
	}
	if err := r.ParseForm(); err != nil{
		fmt.Fprintf(w, "Parseforem error: %v", err)
		return
	}
	fmt.Fprint(w , "Form request successful")
	name := r.FormValue("name")
	address := r.FormValue("Address")
	fmt.Fprint(w, "name:  \n" + name)
	fmt.Fprint(w, "address:  \n" + address)
}


func helloHandler(w http.ResponseWriter, r * http.Request){
	if r.URL.Path != "/hello"{
		http.Error(w, "error 404 not found", http.StatusNotFound)
		return
	}
	if r.Method != "GET"{
		http.Error(w, "method is not found", http.StatusNotFound)
		return
	}
	fmt.Fprint(w, "hello")
}

func main(){
	fileServer := http.FileServer(http.Dir("./static"))
	http.Handle("/", fileServer)
	http.HandleFunc("/form", formHandler)
	http.HandleFunc("/hello", helloHandler)

	fmt.Printf("starting server at port:8080 \n")
	if err := http.ListenAndServe(":8080", nil); err != nil{
		log.Fatal(err)
	}
}
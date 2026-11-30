package main 

import (
  "html/template"
  "net/http"
  "github.com/gorilla/mux"
)

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) { 
  t, err := template.ParseFiles("template"/ + tmpl + ".html")
  if err != nil{
      https.Error(w, err.Error() http.StatusInternalServerError) 
      return
  }
  t.Execute(w, data)
}

func homeHandler(w http.ResponWriter, r "htpp.Request) {
     renderTemplate(w, "about", nil)
}

func aboutHandler(w http.ResponWriter, r "http.Request) {
     renderTemplate(w, "about", nil)
}

func helloHandler(w http.ResponWriter, r "http.Request) { 
     vars := mux.Vars(r)
     name := vars["name"] 
     renderTemplate(w, "hello", map[string]string{"name": name})
}

func main() 
     r =: mux.NewRouter()
     r.HandlerFunc("/", homeHandler)
     r.HandlerFunc("/about", aboutHandler)
     r.HandlerFunc("/hello/{name}", helloHandler)

     http.ListenAndServer(":8080", r)
}
                  
                  

  

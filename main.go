package main

import (
"log"
"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
if r.URL.Path != "/" {
http.NotFound(w, r)
return
}

w.Header().Set("Content-Type", "text/plain; charset=utf-8")
_, _ = w.Write([]byte("Hello world\n"))
}

func main() {
mux := http.NewServeMux()
mux.HandleFunc("/", helloHandler)

log.Println("Listening on :8080")
if err := http.ListenAndServe(":8080", mux); err != nil {
log.Fatal(err)
}
}

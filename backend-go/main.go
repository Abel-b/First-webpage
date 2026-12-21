package main
import ("fmt"; "net/http"; "os"; "github.com/google/uuid")
func main() {
 port := os.Getenv("PORT"); if port == "" { port = "8080" }
 http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){ fmt.Fprintf(w,"SemayCloud Go service %s",uuid.New()) })
 http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request){ fmt.Fprint(w,"go healthy") })
 if err := http.ListenAndServe(":"+port,nil); err != nil { panic(err) }
}
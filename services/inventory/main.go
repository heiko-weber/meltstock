package main
import("encoding/json";"log";"net/http";"time")
func main(){
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(map[string]string{"service":"meltstock-inventory","status":"ok"})})
 mux.HandleFunc("GET /api/v1/info",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");_ = json.NewEncoder(w).Encode(map[string]string{"service":"meltstock-inventory","stage":"web-1-skeleton","data_model":"OpenPrintTag specification"})})
 log.Fatal((&http.Server{Addr:":8082",Handler:mux,ReadHeaderTimeout:5*time.Second}).ListenAndServe())
}

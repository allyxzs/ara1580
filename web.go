package main
import ("encoding/json";"fmt";"net/http")
func writeJSON(w http.ResponseWriter,code int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(code);json.NewEncoder(w).Encode(v)}
func Handler() http.Handler{
 mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){if r.URL.Path!="/"{http.NotFound(w,r);return};w.Header().Set("Content-Type","text/html; charset=utf-8");fmt.Fprint(w,Page())})
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){writeJSON(w,200,map[string]any{"ok":true,"agente":"ara1580","porta":15800})})
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){res,_:=Analyze(DemoInput());writeJSON(w,200,res)})
 mux.HandleFunc("/api/track",func(w http.ResponseWriter,r *http.Request){
  if r.Method!="POST"{writeJSON(w,405,map[string]string{"error":"POST only"});return}
  var in Input;if err:=json.NewDecoder(r.Body).Decode(&in);err!=nil{writeJSON(w,400,map[string]string{"error":err.Error()});return}
  res,err:=Analyze(in);if err!=nil{writeJSON(w,400,map[string]string{"error":err.Error()});return};writeJSON(w,200,res)})
 return mux
}

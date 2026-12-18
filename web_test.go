package main
import ("net/http";"net/http/httptest";"strings";"testing")
func TestHealth(t *testing.T){rec:=httptest.NewRecorder();Handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil));if rec.Code!=200||!strings.Contains(rec.Body.String(),`"agente":"ara1580"`){t.Fatal(rec.Body.String())}}
func TestDemoAPI(t *testing.T){rec:=httptest.NewRecorder();Handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/demo",nil));if rec.Code!=200||!strings.Contains(rec.Body.String(),"metrics"){t.Fatal(rec.Body.String())}}
func TestPostBad(t *testing.T){rec:=httptest.NewRecorder();Handler().ServeHTTP(rec,httptest.NewRequest("POST","/api/track",strings.NewReader("{}")));if rec.Code!=400{t.Fatal(rec.Code)}}
var _ = http.MethodGet

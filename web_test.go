package main

import ("net/http";"net/http/httptest";"strings";"testing")
func TestHealth(t *testing.T){ rec:=httptest.NewRecorder(); handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil))
 if rec.Code!=200||!strings.Contains(rec.Body.String(),`"porta":11840`){t.Fatal(rec.Body.String())} }
func TestAnalyzeAPI(t *testing.T){ rec:=httptest.NewRecorder(); req:=httptest.NewRequest("POST","/api/analyze",strings.NewReader(demoJSON)); handler().ServeHTTP(rec,req)
 if rec.Code!=200||!strings.Contains(rec.Body.String(),`"progress_pct":37.5`){t.Fatal(rec.Body.String())} }
var _ = http.MethodGet

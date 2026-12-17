package main

import ("encoding/json";"io";"net/http")
func handler() http.Handler { mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){ if r.URL.Path!="/" {http.NotFound(w,r);return}; w.Header().Set("Content-Type","text/html; charset=utf-8"); io.WriteString(w,paginaHTML) })
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); io.WriteString(w,`{"ok":true,"agente":"ara1184","porta":11840}`) })
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){ w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(Demo()) })
 mux.HandleFunc("/api/analyze",func(w http.ResponseWriter,r *http.Request){ if r.Method!="POST" {http.Error(w,"POST only",405);return}
   b,_:=io.ReadAll(io.LimitReader(r.Body,1<<20)); res,err:=Analyze(b); w.Header().Set("Content-Type","application/json")
   if err!=nil { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error":err.Error()}); return }; json.NewEncoder(w).Encode(res) })
 return mux }

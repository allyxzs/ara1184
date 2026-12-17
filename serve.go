package main

import ("log";"net/http")
func serve(){ log.Fatal(http.ListenAndServe("127.0.0.1:11840",handler())) }

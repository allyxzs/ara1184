package main

import ("encoding/json";"fmt";"os")
func main(){ args:=os.Args[1:]; lang:="en"; cmd:="demo"; var file string
 for i,a:=range args { if a=="--lang"&&i+1<len(args){lang=args[i+1]}; if a=="--version"{cmd="version"}
   if a=="demo"||a=="analyze"||a=="grafico"||a=="serve"{cmd=a}; if len(a)>5&&a[len(a)-5:]==".json"{file=a} }
 switch cmd{
 case "version": fmt.Println("ara1184 1.0.0")
 case "demo": t:=map[string]string{"en":"ARA 1184 — Grief Plan","pt":"ARA 1184 — Plano de Luto","es":"ARA 1184 — Plan de Duelo"}[lang]; if t==""{t="ARA 1184 — Grief Plan"}
   fmt.Println(t); b,_:=json.MarshalIndent(Demo(),"","  "); fmt.Println(string(b))
 case "analyze": b,err:=os.ReadFile(file); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}
   r,err:=Analyze(b); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}; out,_:=json.MarshalIndent(r,"","  "); fmt.Println(string(out))
 case "grafico": out:="assets/grafico.svg"; for _,a:=range args{if a!="grafico"&&a!="--lang"&&a!=lang{out=a}}
   if err:=os.WriteFile(out,[]byte(graficoSVG),0644);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}; fmt.Println("wrote",out)
 case "serve": fmt.Println("ARA 1184 Grief Plan at http://127.0.0.1:11840"); serve()
 } }

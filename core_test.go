package main

import ("os";"strings";"testing")
func TestDemo(t *testing.T){ r:=Demo(); if r.Total!=8||r.Done!=3||r.ProgressPct!=37.5{t.Fatalf("%+v",r)}
 if len(r.Next)!=3||r.Next[0].Energy!=1{t.Fatalf("next %+v",r.Next)} }
func TestAnalyzeError(t *testing.T){ if _,e:=Analyze([]byte(`{"tasks":[]}`));e==nil{t.Fatal("expected error")} }
func TestI18n(t *testing.T){ for _,k:=range []string{`"en"`,`"pt"`,`"es"`,`data-lang="en"`,`data-lang="pt"`,`data-lang="es"`,"localStorage","ara1184-lang","Plano de Luto","Plan de Duelo","Grief Plan"}{ if !strings.Contains(paginaHTML,k){t.Fatal("missing "+k)} }
 for _,k:=range []string{"subtitle","demo","analyze","disclaimer","footer","desc","result","input","loading"}{ if strings.Count(paginaHTML,`"`+k+`":`)!=3{t.Fatal("key "+k)} } }
func TestReadmes(t *testing.T){ en,_:=os.ReadFile("README.md"); if !strings.Contains(string(en),"README.pt-BR.md")||!strings.Contains(string(en),"README.es.md"){t.Fatal("links")}
 for _,f:=range []string{"README.pt-BR.md","README.es.md"}{ b,_:=os.ReadFile(f); if !strings.Contains(string(b),"README.md"){t.Fatal(f)} } }

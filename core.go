package main

import ("encoding/json";"fmt";"sort")

type Task struct { Title string `json:"title"`; Area string `json:"area"`; DueInDays int `json:"due_in_days"`; Energy int `json:"energy"`; Done bool `json:"done"` }
type Input struct { Tasks []Task `json:"tasks"` }
type Result struct {
 Agent string `json:"agent"`; Total int `json:"total"`; Done int `json:"done"`; ProgressPct float64 `json:"progress_pct"`
 ByArea map[string]int `json:"by_area"`; Next []Task `json:"next_steps"`; Note string `json:"note"`; Disclaimer string `json:"disclaimer"` }
const demoJSON = `{"tasks":[{"title":"Sort documents","area":"practical","due_in_days":2,"energy":3,"done":true},{"title":"Write a letter","area":"emotional","due_in_days":5,"energy":2,"done":false},{"title":"Call a friend","area":"social","due_in_days":1,"energy":1,"done":false},{"title":"Visit a meaningful place","area":"ritual","due_in_days":7,"energy":2,"done":false},{"title":"Pay a bill","area":"practical","due_in_days":3,"energy":2,"done":true},{"title":"Rest without guilt","area":"emotional","due_in_days":0,"energy":1,"done":true},{"title":"Share a meal","area":"social","due_in_days":4,"energy":2,"done":false},{"title":"Light a candle","area":"ritual","due_in_days":6,"energy":1,"done":false}]}`
func Analyze(data []byte) (Result,error){
 var in Input; if err:=json.Unmarshal(data,&in); err!=nil { return Result{},err }
 if len(in.Tasks)==0 { return Result{},fmt.Errorf("no tasks: expected {\"tasks\":[...]}") }
 r:=Result{Agent:"ara1184",Total:len(in.Tasks),ByArea:map[string]int{},Disclaimer:"Not therapy or diagnosis; does not replace a qualified professional."}
 for _,t:=range in.Tasks { r.ByArea[t.Area]++; if t.Done {r.Done++} else {r.Next=append(r.Next,t)} }
 sort.Slice(r.Next,func(i,j int)bool{ if r.Next[i].Energy!=r.Next[j].Energy {return r.Next[i].Energy<r.Next[j].Energy}; return r.Next[i].DueInDays<r.Next[j].DueInDays })
 if len(r.Next)>3 { r.Next=r.Next[:3] }
 if r.Next==nil { r.Next=[]Task{} }
 r.ProgressPct=float64(int(float64(r.Done)/float64(r.Total)*1000))/10
 r.Note="Gentlest first: lowest-energy steps are listed first. Rest is also a step."
 return r,nil }
func Demo() Result { r,_:=Analyze([]byte(demoJSON)); return r }

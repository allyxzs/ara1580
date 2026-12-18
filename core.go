
package main
import ("fmt";"math";"sort";"time")
type Sub struct{Name string `json:"name"`;MonthlyCost float64 `json:"monthlyCost"`;RenewalDate string `json:"renewalDate"`;NoticeDays int `json:"noticeDays"`;UsesPerMonth float64 `json:"usesPerMonth"`;Essential bool `json:"essential"`}
type Input struct{ReferenceDate string `json:"referenceDate"`;Subscriptions []Sub `json:"subscriptions"`}
type Row struct{Name string `json:"name"`;Decision string `json:"decision"`;CancelBy string `json:"cancelBy"`;DaysToCancelBy int `json:"daysToCancelBy"`;AnnualCost float64 `json:"annualCost"`;CostPerUse *float64 `json:"costPerUse"`;Urgent bool `json:"urgent"`}
type Metric struct{Label string `json:"label"`;Value float64 `json:"value"`}
type Result struct{Agent string `json:"agent"`;MonthlyTotal float64 `json:"monthlyTotal"`;AnnualSaving float64 `json:"annualSaving"`;CancelCount int `json:"cancelCount"`;UrgentCount int `json:"urgentCount"`;Rows []Row `json:"rows"`;Metrics []Metric `json:"metrics"`;Lines []string `json:"lines"`;Disclaimer string `json:"disclaimer"`}
func round2(x float64)float64{return math.Round(x*100)/100}
func parseDate(s string)(time.Time,error){return time.Parse("2006-01-02",s)}
func Analyze(in Input)(Result,error){
 if len(in.Subscriptions)==0{return Result{},fmt.Errorf("subscriptions must not be empty")}
 ref,err:=parseDate(in.ReferenceDate);if err!=nil{return Result{},fmt.Errorf("referenceDate must be YYYY-MM-DD")}
 var monthly,saving float64;cancel,urgent:=0,0;rows:=[]Row{}
 for _,s:=range in.Subscriptions{
  if s.MonthlyCost<0||s.NoticeDays<0||s.UsesPerMonth<0{return Result{},fmt.Errorf("negative values are not allowed for %q",s.Name)}
  ren,err:=parseDate(s.RenewalDate);if err!=nil{return Result{},fmt.Errorf("renewalDate for %q must be YYYY-MM-DD",s.Name)}
  cancelBy:=ren.AddDate(0,0,-s.NoticeDays);days:=int(cancelBy.Sub(ref).Hours()/24)
  decision:="keep";var cpu *float64
  if s.UsesPerMonth>0{v:=round2(s.MonthlyCost/s.UsesPerMonth);cpu=&v}
  if !s.Essential&&(s.UsesPerMonth==0||(cpu!=nil&&*cpu>15)){decision="cancel"}else if !s.Essential&&cpu!=nil&&*cpu>8{decision="review"}
  annual:=round2(s.MonthlyCost*12);monthly+=s.MonthlyCost
  urg:=decision=="cancel"&&days>=0&&days<=7
  if decision=="cancel"{cancel++;saving+=annual;if urg{urgent++}}
  rows=append(rows,Row{s.Name,decision,cancelBy.Format("2006-01-02"),days,annual,cpu,urg})
 }
 sort.Slice(rows,func(i,j int)bool{return rows[i].CancelBy<rows[j].CancelBy})
 monthly=round2(monthly);saving=round2(saving)
 lines:=[]string{fmt.Sprintf("monthly total %.2f · cancel %d · annual saving %.2f · urgent cancel-by %d",monthly,cancel,saving,urgent)}
 for _,r:=range rows{if r.Decision=="cancel"{lines=append(lines,fmt.Sprintf("%s: cancel by %s, saves %.2f/year",r.Name,r.CancelBy,r.AnnualCost));break}}
 return Result{Agent:"ara1580",MonthlyTotal:monthly,AnnualSaving:saving,CancelCount:cancel,UrgentCount:urgent,Rows:rows,
  Metrics:[]Metric{{"annual saving",saving},{"cancel",float64(cancel)},{"monthly total",monthly},{"urgent",float64(urgent)}},
  Lines:lines,Disclaimer:DisclaimerEN},nil
}
func DemoInput()Input{return Input{ReferenceDate:"2026-12-18",Subscriptions:[]Sub{
 {"StreamFlix",39.9,"2026-12-25",3,0,false},{"MusicPlus",19.9,"2027-01-10",5,20,false},
 {"CloudBox",29.9,"2026-12-21",2,1,false},{"GymApp",49.9,"2027-01-05",7,2,false},
 {"NewsDaily",12.9,"2027-01-02",1,15,true}}}}

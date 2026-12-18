
package main
import ("os";"regexp";"strings";"testing")
func TestDemoTotals(t *testing.T){r,e:=Analyze(DemoInput());if e!=nil{t.Fatal(e)};if r.MonthlyTotal!=152.5||r.AnnualSaving!=1436.4||r.CancelCount!=3{t.Fatalf("%+v",r)}}
func TestUrgent(t *testing.T){r,_:=Analyze(DemoInput());if r.UrgentCount!=2{t.Fatalf("%+v",r.Rows)}}
func TestCancelBy(t *testing.T){r,_:=Analyze(DemoInput());for _,x:=range r.Rows{if x.Name=="StreamFlix"&&x.CancelBy!="2026-12-22"{t.Fatal(x)}}}
func TestEssentialKept(t *testing.T){r,_:=Analyze(Input{ReferenceDate:"2026-12-18",Subscriptions:[]Sub{{"A",10,"2027-01-01",1,0,true}}});if r.Rows[0].Decision!="keep"||r.AnnualSaving!=0{t.Fatalf("%+v",r)}}
func TestReviewBand(t *testing.T){r,_:=Analyze(Input{ReferenceDate:"2026-12-18",Subscriptions:[]Sub{{"A",20,"2027-01-01",1,2,false}}});if r.Rows[0].Decision!="review"{t.Fatalf("%+v",r.Rows)}}
func TestInvalidDate(t *testing.T){if _,e:=Analyze(Input{ReferenceDate:"18/12/2026",Subscriptions:[]Sub{{"A",1,"2027-01-01",0,1,false}}});e==nil{t.Fatal("expected error")}}
func TestEmpty(t *testing.T){if _,e:=Analyze(Input{ReferenceDate:"2026-12-18"});e==nil{t.Fatal("expected error")}}
func TestChart(t *testing.T){r,_:=Analyze(DemoInput());s:=ChartSVG(r);if !strings.Contains(s,"1436.4")||!strings.Contains(s,"#f87171"){t.Fatal(s)}}
func TestI18nKeysEqual(t *testing.T){p:=Page();keys:=func(seg string)map[string]bool{m:=map[string]bool{};for _,x:=range regexp.MustCompile(`"(\w+)":`).FindAllStringSubmatch(seg,-1){if x[1]!="en"&&x[1]!="pt"&&x[1]!="es"{m[x[1]]=true}};return m}
 en:=keys(p[strings.Index(p,`"en": {`):strings.Index(p,`"pt": {`)]);pt:=keys(p[strings.Index(p,`"pt": {`):strings.Index(p,`"es": {`)]);es:=keys(p[strings.Index(p,`"es": {`):strings.Index(p,`};const DEMO`)])
 if len(en)!=len(pt)||len(en)!=len(es){t.Fatalf("%d %d %d",len(en),len(pt),len(es))}
 for k:=range en{if !pt[k]||!es[k]{t.Fatalf("missing %s",k)}}
 for _,s:=range []string{"data-lang","localStorage","ara1580-lang","not legal advice"}{if !strings.Contains(p,s){t.Fatalf("page missing %s",s)}}}
func TestReadmes(t *testing.T){for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,e:=os.ReadFile(f);if e!=nil{t.Fatal(e)};s:=string(b);for _,x:=range []string{"README.pt-BR.md","README.es.md","demo.gif"}{if !strings.Contains(s,x){t.Fatalf("%s missing %s",f,x)}}}}

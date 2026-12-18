package main
import ("fmt";"strings")
func ChartSVG(r Result) string {
 max:=0.0;for _,m:=range r.Metrics{if m.Value>max{max=m.Value}};if max==0{max=1}
 var b strings.Builder
 b.WriteString(fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 360\"><rect width=\"720\" height=\"360\" fill=\"#0b0f17\"/><text x=\"28\" y=\"42\" font-family=\"sans-serif\" font-size=\"24\" fill=\"#fff\">ARA 1580 — Subscription Cancellation Tracker</text>",))
 for i,m:=range r.Metrics{y:=80+i*64;w:=m.Value/max*430
  b.WriteString(fmt.Sprintf("<text x=\"28\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#b9c4d6\">%s</text><rect x=\"190\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"8\" fill=\"#f87171\"/><text x=\"%0.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" fill=\"#fff\">%g</text>",y+20,m.Label,y,w,200+w,y+20,m.Value))}
 b.WriteString("</svg>\n");return b.String()
}

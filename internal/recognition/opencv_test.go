package recognition

import (
 "context"
 "io"
 "net/http"
 "strings"
 "testing"
)
type roundTripFunc func(*http.Request)(*http.Response,error)
func(f roundTripFunc) RoundTrip(r *http.Request)(*http.Response,error){ return f(r) }

func TestValidateImageURL(t *testing.T){
 cases:=[]struct{url string;ok bool}{
  {"https://images.example.com/a.jpg",true},{"http://images.example.com/a.jpg",false},
  {"https://localhost/a.jpg",false},{"https://192.168.1.2/a.jpg",false},
  {"https://127.0.0.1/a.jpg",false},{"https://user:pass@example.com/a.jpg",false},
 }
 for _,tc:=range cases { err:=ValidateImageURL(tc.url); if tc.ok&&err!=nil {t.Errorf("%s: %v",tc.url,err)}; if !tc.ok&&err==nil {t.Errorf("%s: expected rejection",tc.url)} }
}
func TestAnalyze(t *testing.T){
 c,err:=New("http://opencv:8090"); if err!=nil {t.Fatal(err)}
 c.http=&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
  if r.URL.Path!="/detect" {t.Fatalf("unexpected path %s",r.URL.Path)}
  return &http.Response{StatusCode:200,Header:make(http.Header),Body:io.NopCloser(strings.NewReader(`{"faces":[{"top_row":0.1,"left_col":0.2,"bottom_row":0.8,"right_col":0.7}]}`))},nil
 })}
 got,err:=c.Analyze(context.Background(),"https://images.example.com/a.jpg"); if err!=nil {t.Fatal(err)}
 if len(got.Faces)!=1 || got.Faces[0].RightCol!=0.7 {t.Fatalf("unexpected result: %+v",got)}
}

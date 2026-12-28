package cloudinary

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"zexen/internal/config"
)

func TestCleanup(t *testing.T) {
	const token = "24a7162f-1720-4726-a5f4-d58519d1e434"
	const id = "zexen/"+token+"/"+token+"/video"
	cfg := config.Config{CloudName:"fixture",CloudKey:"test",CloudSecret:"test"}
	old := client.Transport
	defer func(){ client.Transport=old }()
	for _,tc := range []struct {
		status int
		version int64
		permitted bool
		destroy int
		want string
	}{
		{404,0,true,0,"ABSENT"},
		{503,0,true,0,"UNKNOWN"},
		{200,1,true,0,"UNKNOWN"},
		{200,2,false,0,"UNSAFE"},
		{200,2,true,500,"UNKNOWN"},
		{200,0,true,200,"DESTROYED"},
	} {
		destroys:=0
		client.Transport=transport(func(r *http.Request)(*http.Response,error){
			status:=tc.status
			body:=`{"public_id":"`+id+`","version":2,"asset_id":"asset","resource_type":"video"}`
			if status==404 {
				body=`{"error":{"message":"missing"}}`
			}
			if r.URL.Host!="api.cloudinary.com" || r.URL.Scheme!="https" {
				t.Fatal("origin")
			}
			if r.Method=="POST" {
				destroys++
				if r.FormValue("public_id")!=id || r.FormValue("invalidate")!="true" {
					t.Fatal("target")
				}
				body=`{"result":"ok"}`
				status=tc.destroy
				_ = r.Body.Close()
			}
			return &http.Response{StatusCode:status,Header:http.Header{"Retry-After":{"90"}},Body:io.NopCloser(strings.NewReader(body))},nil
		})
		got,wait:=Cleanup(context.Background(),cfg,"video",id,tc.version,func(v int64) bool {return v==2 && tc.permitted})
		if got!=tc.want || (destroys==1)!=(tc.destroy!=0) || tc.status==503 && wait!=90 {
			t.Fatalf("cleanup %s %d",got,destroys)
		}
	}
}

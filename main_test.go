package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShowcaseRoutes(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path    string
		status  int
		content string
	}{
		{"/", 200, "日本企业官网制作"}, {"/templates", 200, "/preview/1"}, {"/contact", 200, "联系工作室"}, {"/preview/1", 200, "COMPANY SNAPSHOT"},
		{"/preview/2", 200, "t2-hero"}, {"/?tpl_no=2", 302, ""},
		{"/preview/3", 404, ""}, {"/missing", 404, ""},
		{"/static/css/tpl02-refresh.css", 200, "t2-hero"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status %d: %s", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), tc.content) {
				t.Fatalf("missing %q", tc.content)
			}
			if strings.Contains(w.Body.String(), "<no value>") {
				t.Fatal("missing demo data")
			}
		})
	}
}

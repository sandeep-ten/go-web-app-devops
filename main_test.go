
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestPages(t *testing.T) {
    tests := []struct {
        name    string
        handler http.HandlerFunc
    }{
        {"Home", homePage},
        {"Courses", coursePage},
        {"About", aboutPage},
        {"Contact", contactPage},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            req := httptest.NewRequest("GET", "/", nil)
            rr := httptest.NewRecorder()

            tc.handler.ServeHTTP(rr, req)

            if rr.Code != http.StatusOK {
                t.Errorf("got status %v, want %v",
                    rr.Code, http.StatusOK)
            }

            expected := "text/html; charset=utf-8"
            if contentType := rr.Header().Get("Content-Type"); contentType != expected {
                t.Errorf("got Content-Type %v, want %v",
                    contentType, expected)
            }
        })
    }
}


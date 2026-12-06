package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pakk36/todo-api/internal/task"
)

func newServer() http.Handler {
	store := task.NewStore()
	h := NewHandler(store)
	return h.Routes()
}

func TestCreate(t *testing.T) {

	cases := []struct {
		name string
		body string
		want int
	}{
		{"valid", `{"title":"test"}`, http.StatusCreated},
		{"empty title", `{"title":""}`, http.StatusBadRequest},
		{"spaces in title", `{"title":"    "}`, http.StatusBadRequest},
		{"long title", `{"title":"qwertyuiopasdfghjklzxcvbnm0123456789qwertyuiopasdfghjklzxcvbnm0123456789qwertyuiopasdfghjklzxcvbnm0123456789"}`, http.StatusBadRequest},
	}

	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(testcase.body))
			rec := httptest.NewRecorder()
			newServer().ServeHTTP(rec, req)

			if rec.Code != testcase.want {
				t.Errorf("got %d want %d", rec.Code, testcase.want)
			}
		})
	}
}

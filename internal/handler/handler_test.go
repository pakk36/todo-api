package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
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

func TestGet(t *testing.T) {
	cases := []struct {
		name string
		id   string
		want int
	}{
		{"valid", "1", http.StatusOK},
		{"not created", "999", http.StatusNotFound},
		{"zero", "0", http.StatusBadRequest},
		{"text", "hello", http.StatusBadRequest},
		{"minus", "-1", http.StatusBadRequest},
	}
	store := task.NewStore()
	_, crtErr := store.Create(task.Task{Title: "Test"})
	if crtErr != nil {
		t.Fatal("Create failed")
	}
	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tasks/"+testcase.id, nil)
			rec := httptest.NewRecorder()
			NewHandler(store).Routes().ServeHTTP(rec, req)

			if rec.Code != testcase.want {
				t.Errorf("got %d want %d", rec.Code, testcase.want)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	cases := []struct {
		name        string
		id          string
		want        int
		deleteFirst bool
	}{
		{"valid", "1", http.StatusNoContent, false},
		{"deleted before", "1", http.StatusNotFound, true},
		{"not created", "999", http.StatusNotFound, false},
		{"zero", "0", http.StatusBadRequest, false},
		{"text", "hello", http.StatusBadRequest, false},
		{"minus", "-1", http.StatusBadRequest, false},
	}

	for _, testcase := range cases {
		t.Run(testcase.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/tasks/"+testcase.id, nil)
			rec := httptest.NewRecorder()
			store := task.NewStore()
			_, crtErr := store.Create(task.Task{Title: "Test"})
			if crtErr != nil {
				t.Fatalf("create failed: %v", crtErr)
			}

			if testcase.deleteFirst {
				id, convErr := strconv.Atoi(testcase.id)
				if convErr != nil || id < 1 {
					id = 0
				}
				delErr := store.Delete(id)
				if delErr != nil {
					t.Fatalf("delete failed: %v", delErr)
				}
			}

			NewHandler(store).Routes().ServeHTTP(rec, req)
			if rec.Code != testcase.want {
				t.Errorf("got %d want %d", rec.Code, testcase.want)
			}
		})
	}
}

func TestPatch(t *testing.T) {
	cases := []struct {
		name string
		id   string
		body string
		want int
	}{
		{"completed mark", "1", `{"completed":true}`, http.StatusOK},
		{"no title", "1", `{"title":""}`, http.StatusBadRequest},
		{"spaces in title", "1", `{"title":"   "}`, http.StatusBadRequest},
		{"long title", "1", `{"title":"qwertyuiopasdfghjklzxcvbnm0123456789qwertyuiopasdfghjklzxcvbnm0123456789qwertyuiopasdfghjklzxcvbnm0123456789"}`, http.StatusBadRequest},
		{"description change", "1", `{"description":"just some test text"}`, http.StatusOK},
		{"invalid id zero", "0", `{"title":"Test"}`, http.StatusBadRequest},
		{"not created", "1233", `{"completed":true}`, http.StatusNotFound},
		{"invalid id text", "hi", `{"title":"Test"}`, http.StatusBadRequest},
		{"invalid id minus", "-1", `{"title":"Test"}`, http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, "/tasks/"+tc.id, strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			store := task.NewStore()
			_, crtErr := store.Create(task.Task{Title: "Hello"})
			if crtErr != nil {
				t.Fatalf("create failed: %v", crtErr)
			}
			NewHandler(store).Routes().ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("got %d want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestList(t *testing.T) {
	cases := []struct {
		name      string
		want      int
		emptyList bool
		wantLen   int
	}{
		{"valid", http.StatusOK, false, 1},
		{"empty list", http.StatusOK, true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
			rec := httptest.NewRecorder()

			store := task.NewStore()
			if !tc.emptyList {
				_, crtErr := store.Create(task.Task{Title: "Test"})
				if crtErr != nil {
					t.Fatal("Create failed")
				}

			}
			NewHandler(store).Routes().ServeHTTP(rec, req)

			if tc.emptyList && strings.TrimSpace(rec.Body.String()) != "[]" {
				if strings.TrimSpace(rec.Body.String()) != "[]" {
					t.Errorf("want []")
				}
			}

			var got []task.Task
			if decErr := json.NewDecoder(rec.Body).Decode(&got); decErr != nil {
				t.Fatalf("Decoder Error : %v", decErr)
			}

			if tc.wantLen != len(got) {
				t.Errorf("got %d want %d", len(got), tc.wantLen)
			}

			if rec.Code != tc.want {
				t.Errorf("got %d want %d", rec.Code, tc.want)
			}
		})
	}
}

package client

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_api"
)

type deleteTestResponse struct {
	Ok bool `json:"ok"`
}

func TestDeleteWithHeadersDecodesSuccessResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("expected DELETE, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(deleteTestResponse{Ok: true})
	}))
	defer server.Close()

	var response deleteTestResponse
	err := deleteWithHeaders(server.URL, nil, nil, &response)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !response.Ok {
		t.Fatal("expected the response body to be decoded")
	}
}

func TestDeleteWithHeadersMapsKnownErrorCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(hz_api.ErrorResponse{Code: "NOT_FOUND", Message: "nope", Status: http.StatusNotFound})
	}))
	defer server.Close()

	sentinel := errors.New("mapped not found")
	err := deleteWithHeaders(server.URL, nil, map[string]error{"NOT_FOUND": sentinel}, nil)
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected the mapped sentinel error, got %v", err)
	}
}

func TestDeleteWithHeadersFallsBackToGenericErrorForUnmappedCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(hz_api.ErrorResponse{Code: "SOMETHING_ELSE", Message: "boom", Status: http.StatusInternalServerError})
	}))
	defer server.Close()

	err := deleteWithHeaders(server.URL, nil, map[string]error{"NOT_FOUND": errors.New("unused")}, nil)
	if !errors.Is(err, ErrHazelmereClient) {
		t.Fatalf("expected ErrHazelmereClient, got %v", err)
	}
}

func TestDeleteWithHeadersSendsProvidedHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Fatalf("expected the Authorization header to be forwarded, got %q", r.Header.Get("Authorization"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	err := deleteWithHeaders(server.URL, map[string]string{"Authorization": "Bearer token"}, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

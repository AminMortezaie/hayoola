package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeRejectsTrailingJSON(t *testing.T) {
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"question":"one"} {"question":"two"}`))
	var body struct {
		Question string `json:"question"`
	}
	if err := decode(httptest.NewRecorder(), r, &body); err == nil {
		t.Fatal("expected trailing JSON to be rejected")
	}
}

func TestDecodeAcceptsSingleJSONValue(t *testing.T) {
	r := httptest.NewRequest("POST", "/", strings.NewReader(`{"question":"one"}`))
	var body struct {
		Question string `json:"question"`
	}
	if err := decode(httptest.NewRecorder(), r, &body); err != nil || body.Question != "one" {
		t.Fatalf("decode got body=%+v err=%v", body, err)
	}
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type httpDoer interface {
	Do(*http.Request) (*http.Response, error)
}

// post sends a JSON body and decodes the JSON answer (at most 1 MiB) into answer. It returns the
// HTTP status and the answer's message, cut to 300 characters: a Kubernetes or VCF Automation
// error's message, at the top or in the status, or else an HTTP error's status text. A successful
// answer that is not JSON is an error.
func post(client httpDoer, url, bearer string, body, answer any) (code int, message string, err error) {
	b, err := json.Marshal(body)
	if err != nil {
		return 0, "", err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	code = resp.StatusCode
	if err != nil {
		return code, "", err
	} else if code/100 == 2 && !json.Valid(data) {
		return code, "", fmt.Errorf("the answer (HTTP %d) is not JSON", code)
	}
	// Decoding goes on past a field of another type, such as a Kubernetes Status's status string.
	var e struct {
		Message string
		Status  struct{ Message string }
	}
	_ = json.Unmarshal(data, answer)
	_ = json.Unmarshal(data, &e)
	message = e.Message
	if message == "" {
		message = e.Status.Message
	}
	if message == "" && code/100 != 2 {
		message = http.StatusText(code)
	}
	if len(message) > 300 {
		message = message[:300]
	}
	return code, strings.TrimSpace(message), nil
}

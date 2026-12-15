package claudecode

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAcceptanceLatestResponse(t *testing.T) {
	var cases []struct {
		Name, Body, Snippet, Version string
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_ACCEPTANCE_LATEST_CASES")), &cases); err != nil || len(cases) == 0 {
		t.Fatalf("TestAcceptanceLatestResponse: got %d cases and decode error %v, want nonempty cases and no error", len(cases), err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /latest", func(w http.ResponseWriter, _ *http.Request) {
				if _, err := io.WriteString(w, tc.Body); err != nil {
					t.Errorf("latest response write: got %v, want no error", err)
				}
			})
			server := httptest.NewServer(mux)
			t.Cleanup(server.Close)
			t.Setenv(SeamEnv, server.URL)
			wantWhy := ""
			if tc.Version == "" {
				wantWhy = `malformed answer: ` + server.URL + `/latest did not answer a version like 2.1.319: "` + tc.Snippet + `"`
			}
			version, why := (&adapter{}).lookupLatest(t.Context())
			if version != tc.Version || why != wantWhy {
				t.Errorf("lookupLatest: got (%q, %q), want (%q, %q)", version, why, tc.Version, wantWhy)
			}
		})
	}
}

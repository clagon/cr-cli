package cmd

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/clagon/crgo"
)

func TestClanGet(t *testing.T) {
	// Restore factory/opts after tests
	originalFactory := clientFactory
	originalOpts := clientOpts
	defer func() {
		clientFactory = originalFactory
		clientOpts = originalOpts
	}()

	t.Run("success case", func(t *testing.T) {
		mockResponse := `{
			"name": "My Clan",
			"tag": "#ABC123",
			"type": "inviteOnly",
			"clanScore": 45000,
			"clanWarTrophies": 1200,
			"members": 48,
			"requiredTrophies": 4000,
			"location": {
				"name": "Japan"
			},
			"description": "Welcome to my clan"
		}`

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.EscapedPath() != "/clans/%23ABC123" {
				t.Errorf("expected escaped path /clans/%%23ABC123, got %q", r.URL.EscapedPath())
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(mockResponse))
		}))
		defer server.Close()

		// Configure client to use the mock server
		clientOpts = []crgo.ClientOption{
			crgo.WithBaseURL(server.URL),
		}

		// Inject mock token to avoid resolution error
		flagToken = "mock_token"
		defer func() { flagToken = "" }()

		var buf bytes.Buffer
		rootCmd.SetOut(&buf)
		rootCmd.SetArgs([]string{"clan", "get", "#ABC123"})

		err := rootCmd.Execute()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		output := buf.String()
		expectedFields := []string{
			"NAME:               My Clan",
			"TAG:                #ABC123",
			"TYPE:               inviteOnly",
			"SCORE:              45000",
			"WAR TROPHIES:       1200",
			"MEMBERS:            48",
			"REQUIRED TROPHIES:  4000",
			"LOCATION:           Japan",
			"DESCRIPTION:        Welcome to my clan",
		}

		for _, field := range expectedFields {
			if !strings.Contains(output, field) {
				t.Errorf("expected output to contain %q, but got:\n%s", field, output)
			}
		}
	})

	t.Run("404 not found case", func(t *testing.T) {
		mockResponse := `{
			"reason": "notFound",
			"message": "Clan not found"
		}`

		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(mockResponse))
		}))
		defer server.Close()

		// Configure client to use the mock server
		clientOpts = []crgo.ClientOption{
			crgo.WithBaseURL(server.URL),
		}

		// Inject mock token
		flagToken = "mock_token"
		defer func() { flagToken = "" }()

		var buf bytes.Buffer
		rootCmd.SetOut(&buf)
		rootCmd.SetErr(&buf)
		rootCmd.SetArgs([]string{"clan", "get", "#XYZ999"})

		err := rootCmd.Execute()
		if err == nil {
			t.Fatal("expected error, but got nil")
		}

		expectedErrorMsg := "見つかりません"
		if !strings.Contains(err.Error(), expectedErrorMsg) {
			t.Errorf("expected error message to contain %q, but got %q", expectedErrorMsg, err.Error())
		}
	})
}

func TestClanSearchValidation(t *testing.T) {
	flagToken = "mock_token"
	defer func() { flagToken = "" }()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"clan", "search"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error, but got nil")
	}

	expectedErrorMsg := "検索条件を1つ以上指定してください"
	if !strings.Contains(err.Error(), expectedErrorMsg) {
		t.Errorf("expected error message to contain %q, but got %q", expectedErrorMsg, err.Error())
	}
}

func TestRankingValidation(t *testing.T) {
	flagToken = "mock_token"
	defer func() { flagToken = "" }()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"ranking", "clans", "invalid-id"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error, but got nil")
	}

	expectedErrorMsg := "ロケーションIDは整数または 'global' で指定してください"
	if !strings.Contains(err.Error(), expectedErrorMsg) {
		t.Errorf("expected error message to contain %q, but got %q", expectedErrorMsg, err.Error())
	}
}

func TestPaginationLimitValidation(t *testing.T) {
	flagToken = "mock_token"
	defer func() { flagToken = "" }()

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"cards", "list", "--limit", "-5"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error, but got nil")
	}

	expectedErrorMsg := "--limit には 0 以上の整数を指定してください"
	if !strings.Contains(err.Error(), expectedErrorMsg) {
		t.Errorf("expected error message to contain %q, but got %q", expectedErrorMsg, err.Error())
	}
}

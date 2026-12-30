package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cryptkeeperhq/terraform-provider-cryptkeeper/internal/client"
)

func TestClientAndProviderRegistration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ck_test_token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/api/kms/keys" {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(apiManagedKey{
				ID:             "key-123",
				Name:           "prod-s3-cmk",
				Algorithm:      "AES-256-GCM",
				BackendID:      "aws-prod",
				KeyMode:        "cloud-native",
				State:          "Active",
				ExternalRef:    "arn:aws:kms:us-east-1:123456789012:key/abc-123",
				CurrentVersion: 1,
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "ck_test_token", "", false)
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}
	var got apiManagedKey
	if err := c.Do(context.Background(), http.MethodPost, "/kms/keys", map[string]string{"name": "prod-s3-cmk"}, &got); err != nil {
		t.Fatalf("c.Do: %v", err)
	}
	if got.ExternalRef != "arn:aws:kms:us-east-1:123456789012:key/abc-123" {
		t.Fatalf("unexpected external_ref: %q", got.ExternalRef)
	}

	p := New("test")().(*CryptKeeperProvider)
	if len(p.Resources(context.Background())) != 3 {
		t.Fatalf("expected 3 resources, got %d", len(p.Resources(context.Background())))
	}
	if len(p.DataSources(context.Background())) != 1 {
		t.Fatalf("expected 1 data source, got %d", len(p.DataSources(context.Background())))
	}
}

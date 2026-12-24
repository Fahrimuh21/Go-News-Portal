package config

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestNewR2ClientUsesConfiguredLocalEndpoint(t *testing.T) {
	requestPath := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestPath <- r.URL.Path
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Name>portalnews-local</Name><KeyCount>0</KeyCount><MaxKeys>1000</MaxKeys></ListBucketResult>`))
	}))
	defer server.Close()

	cfg := Config{
		R2: CloudflareR2{
			ApiKey:    "local-access-key",
			ApiSecret: "local-secret-key",
			Endpoint:  server.URL,
		},
	}

	client, err := cfg.NewR2Client()
	if err != nil {
		t.Fatalf("NewR2Client() error = %v", err)
	}
	_, err = client.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
		Bucket: aws.String("portalnews-local"),
	})
	if err != nil {
		t.Fatalf("ListObjectsV2() error = %v", err)
	}

	if got := <-requestPath; got != "/portalnews-local" {
		t.Errorf("request path = %q, want %q", got, "/portalnews-local")
	}
}

func TestNewR2ClientRequiresEndpointOrAccountID(t *testing.T) {
	cfg := Config{
		R2: CloudflareR2{
			ApiKey:    "local-access-key",
			ApiSecret: "local-secret-key",
		},
	}
	_, err := cfg.NewR2Client()
	if err == nil {
		t.Fatal("NewR2Client() error = nil, want missing endpoint error")
	}
	if !strings.Contains(err.Error(), "CLOUDFLARE_R2_ENDPOINT or CLOUDFLARE_R2_ACCOUNT_ID") {
		t.Fatalf("NewR2Client() error = %q, want missing endpoint or account ID", err)
	}
}

func TestNewR2ClientRequiresCredentials(t *testing.T) {
	cfg := Config{
		R2: CloudflareR2{
			Endpoint: "http://127.0.0.1:8787/cdn-cgi/local/r2/s3",
		},
	}
	_, err := cfg.NewR2Client()
	if err == nil {
		t.Fatal("NewR2Client() error = nil, want missing credentials error")
	}
	if !strings.Contains(err.Error(), "CLOUDFLARE_R2_API_KEY and CLOUDFLARE_R2_API_SECRET") {
		t.Fatalf("NewR2Client() error = %q, want missing API credentials", err)
	}
}

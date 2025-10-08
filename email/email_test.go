package email

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-gandi/go-gandi/config"
	"github.com/go-gandi/go-gandi/internal/client"
	"github.com/stretchr/testify/assert"
)

func TestNew(t *testing.T) {
	cfg := config.Config{
		APIKey: "test-key",
		APIURL: "https://api.gandi.net/v5/",
	}
	email := New(cfg)
	assert.NotNil(t, email)
}

func TestNewFromClient(t *testing.T) {
	mockClient := client.Gandi{}
	email := NewFromClient(mockClient)
	assert.NotNil(t, email)
}

func TestListMailboxes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []ListMailboxResponse{
			{Login: "test@example.com"},
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	mailboxes, err := email.ListMailboxes("example.com")
	assert.NoError(t, err)
	assert.Len(t, mailboxes, 1)
}

func TestGetMailbox(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := MailboxResponse{Login: "test@example.com"}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	mailbox, err := email.GetMailbox("example.com", "test")
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", mailbox.Login)
}

func TestCreateEmail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	req := CreateEmailRequest{Login: "test@example.com"}
	err := email.CreateEmail("example.com", req)
	assert.NoError(t, err)
}

func TestUpdateEmail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	req := UpdateEmailRequest{}
	err := email.UpdateEmail("example.com", "test", req)
	assert.NoError(t, err)
}

func TestDeleteEmail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	err := email.DeleteEmail("example.com", "test")
	assert.NoError(t, err)
}

func TestCreateForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	req := CreateForwardRequest{Source: "test@example.com"}
	err := email.CreateForward("example.com", req)
	assert.NoError(t, err)
}

func TestGetForwards(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Contains(t, r.URL.Path, "/forwards/example.com")
				assert.Equal(t, "", r.URL.RawQuery)

				response := []GetForwardRequest{
					{Source: "test@example.com"},
				}
				json.NewEncoder(w).Encode(response)
			}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	forwards, err := email.GetForwards("example.com")
	assert.NoError(t, err)
	assert.Len(t, forwards, 1)
}

func TestGetForwards_InvalidDomain(t *testing.T) {
	cfg := config.Config{}
	email := New(cfg)

	_, err := email.GetForwards("invalid-domain")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid domain name")
}

func TestGetForwardsWithQueryParameters(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Contains(t, r.URL.Path, "/forwards/example.com")
				assert.Equal(t, "page=1&per_page=10&sort_by=source&source=test", r.URL.RawQuery)

				response := []GetForwardRequest{
					{Source: "test@example.com"},
				}
				json.NewEncoder(w).Encode(response)
			}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)
	parameters := GetForwardQueryParameters{
		Source:  "test",
		Page:    1,
		PerPage: 10,
		SortBy:  "source",
	}

	forwards, err := email.GetForwardsWithQueryParameters("example.com", parameters)
	assert.NoError(t, err)
	assert.Len(t, forwards, 1)
}

func TestGetForwardsWithQueryParameters_InvalidDomain(t *testing.T) {
	cfg := config.Config{}
	email := New(cfg)
	parameters := GetForwardQueryParameters{}

	_, err := email.GetForwardsWithQueryParameters("invalid-domain", parameters)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid domain name")
}

func TestUpdateForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	req := UpdateForwardRequest{}
	err := email.UpdateForward("example.com", "test@example.com", req)
	assert.NoError(t, err)
}

func TestDeleteForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	cfg := config.Config{APIURL: server.URL + "/"}
	email := New(cfg)

	err := email.DeleteForward("example.com", "test@example.com")
	assert.NoError(t, err)
}

func TestIsValidDomainName(t *testing.T) {
	tests := []struct {
		domain   string
		expected bool
	}{
		{"example.com", true},
		{"sub.example.com", false},
		{"example-site.com", true},
		{"invalid", false},
		{"", false},
		{".com", false},
		{"example.", false},
		{"ex ample.com", false},
	}

	for _, test := range tests {
		result := isValidDomainName(test.domain)
		assert.Equal(t, test.expected, result, "Domain: %s", test.domain)
	}
}

func TestAssertValidDomainName(t *testing.T) {
	err := assertValidDomainName("example.com")
	assert.NoError(t, err)

	err = assertValidDomainName("invalid-domain")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid domain name")
}

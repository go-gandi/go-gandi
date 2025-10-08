package email

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/go-gandi/go-gandi/config"
	"github.com/go-gandi/go-gandi/internal/client"
	"github.com/google/go-querystring/query"
)

// New returns an instance of the Email API client
func New(config config.Config) *Email {
	client := client.New(config.APIKey, config.PersonalAccessToken, config.APIURL, config.SharingID, config.Debug, config.DryRun, config.Timeout)
	client.SetEndpoint("email/")
	return &Email{client: *client}
}

// NewFromClient returns an instance of the Email API client
func NewFromClient(g client.Gandi) *Email {
	g.SetEndpoint("email/")
	return &Email{client: g}
}

// ListMailboxes list mailboxes attached to domain
func (e *Email) ListMailboxes(domain string) (mailboxes []ListMailboxResponse, err error) {
	_, elements, err := e.client.GetCollection("/mailboxes/"+domain, nil)
	if err != nil {
		return nil, err
	}
	for _, element := range elements {
		var mailbox ListMailboxResponse
		err := json.Unmarshal(element, &mailbox)
		if err != nil {
			return nil, err
		}
		mailboxes = append(mailboxes, mailbox)
	}
	return mailboxes, nil
}

// GetMailbox returns all the parameters linked to a specific mailbox
func (e *Email) GetMailbox(domain, mailbox_id string) (mailbox MailboxResponse, err error) {
	_, err = e.client.Get("mailboxes/"+domain+"/"+mailbox_id, nil, &mailbox)
	return
}

// CreateEmail creates a new mailbox for the given domain
func (e *Email) CreateEmail(domain string, req CreateEmailRequest) (err error) {
	_, err = e.client.Post("mailboxes/"+domain, req, nil)
	return
}

// UpdateEmail update mailbox parameters
func (e *Email) UpdateEmail(domain, mailbox_id string, req UpdateEmailRequest) (err error) {
	_, err = e.client.Patch("mailboxes/"+domain+"/"+mailbox_id, req, nil)
	return
}

// DeleteEmail remove mailbox
func (e *Email) DeleteEmail(domain, mailbox_id string) (err error) {
	_, err = e.client.Delete("mailboxes/"+domain+"/"+mailbox_id, nil, nil)
	return
}

// CreateForward creates forwarding
func (e *Email) CreateForward(domain string, req CreateForwardRequest) (err error) {
	_, err = e.client.Post("forwards/"+domain, req, nil)
	return
}

// GetForwards retrieves the first 25 forwardings for domain
// Doesn't support pagination or filtering
func (e *Email) GetForwards(domain string) (forwards []GetForwardRequest, err error) {
	if err = assertValidDomainName(domain); err != nil {
		return nil, err
	}

	var queryString string = fmt.Sprintf("forwards/%s", domain)

	_, err = e.client.Get(queryString, nil, &forwards)
	return
}

// GetForwardsWithQueryParameters retrieves forwardings for domain
// with pagination and filtering
func (e *Email) GetForwardsWithQueryParameters(
	domain string,
	parameters GetForwardQueryParameters,
) (forwards []GetForwardRequest, err error) {
	if err = assertValidDomainName(domain); err != nil {
		return nil, err
	}

	parametersValues, err := query.Values(parameters)
	if err != nil {
		return nil, err
	}

	var queryParams string = parametersValues.Encode()

	var queryString string = fmt.Sprintf(
		"forwards/%s?%s",
		domain,
		queryParams,
	)

	_, err = e.client.Get(queryString, nil, &forwards)
	return
}

// UpdateForward update forwarding
func (e *Email) UpdateForward(domain, source string, req UpdateForwardRequest) (err error) {
	_, err = e.client.Put("forwards/"+domain+"/"+source, req, nil)
	return
}

// DeleteForward delete forwarding
func (e *Email) DeleteForward(domain, source string) (err error) {
	_, err = e.client.Delete("forwards/"+domain+"/"+source, nil, nil)
	return
}

func assertValidDomainName(domain string) (err error) {
	if !isValidDomainName(domain) {
		return fmt.Errorf("invalid domain name: %s", domain)
	}
	return nil
}

// Ensure string is a domain name.
func isValidDomainName(domain string) bool {
	// Regular expression to validate domain name
	regex := `^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)[a-zA-Z]{2,}$`
	match, _ := regexp.MatchString(regex, domain)
	return match
}

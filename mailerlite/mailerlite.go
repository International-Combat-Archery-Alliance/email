package mailerlite

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/International-Combat-Archery-Alliance/email"
	"github.com/mailerlite/mailerlite-go"
)

var _ email.SubscriberManager = &MailerLiteManager{}

type subscriberTransport interface {
	Upsert(ctx context.Context, subscriber *mailerlite.UpsertSubscriber) (*mailerlite.RootSubscriber, *mailerlite.Response, error)
}

type groupTransport interface {
	List(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error)
	Create(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error)
	Assign(ctx context.Context, groupID, subscriberID string) (*mailerlite.RootGroup, *mailerlite.Response, error)
}

type MailerLiteManager struct {
	subscriber subscriberTransport
	group      groupTransport
}

type MailerLiteOption func(*mailerlite.Client)

func WithHTTPClient(c *http.Client) MailerLiteOption {
	return func(cl *mailerlite.Client) {
		cl.SetHttpClient(c)
	}
}

func NewMailerLiteManager(apiKey string, opts ...MailerLiteOption) *MailerLiteManager {
	client := mailerlite.NewClient(apiKey)
	for _, opt := range opts {
		opt(client)
	}
	return &MailerLiteManager{
		subscriber: client.Subscriber,
		group:      client.Group,
	}
}

func NewMailerLiteManagerWithClients(subscriber subscriberTransport, group groupTransport) *MailerLiteManager {
	return &MailerLiteManager{
		subscriber: subscriber,
		group:      group,
	}
}

func (m *MailerLiteManager) CreateGroup(ctx context.Context, name string) (string, error) {
	group, _, err := m.group.Create(ctx, name)
	if err != nil {
		return "", mapMailerLiteError(err)
	}
	return group.Data.ID, nil
}

func (m *MailerLiteManager) FindOrCreateGroup(ctx context.Context, name string) (string, error) {
	groups, _, err := m.group.List(ctx, &mailerlite.ListGroupOptions{
		Filters: &[]mailerlite.Filter{
			{Name: "name", Value: name},
		},
	})
	if err != nil {
		return "", mapMailerLiteError(err)
	}

	if len(groups.Data) > 0 {
		return groups.Data[0].ID, nil
	}

	return m.CreateGroup(ctx, name)
}

func (m *MailerLiteManager) AddSubscriberToGroup(ctx context.Context, subscriberEmail, subscriberName, groupID string) error {
	sub, _, err := m.subscriber.Upsert(ctx, &mailerlite.UpsertSubscriber{
		Email: subscriberEmail,
		Fields: map[string]interface{}{
			"name": subscriberName,
		},
	})
	if err != nil {
		return mapMailerLiteError(err)
	}

	_, _, err = m.group.Assign(ctx, groupID, sub.Data.ID)
	if err != nil {
		return mapMailerLiteError(err)
	}

	return nil
}

func mapMailerLiteError(err error) error {
	var authErr *mailerlite.AuthError
	if errors.As(err, &authErr) {
		return email.NewUnverifiedDomainError("mailerlite authentication failed", err)
	}

	var rateLimitErr *mailerlite.RateLimitError
	if errors.As(err, &rateLimitErr) {
		return email.NewRateLimitedError("mailerlite rate limit exceeded", err)
	}

	var errResp *mailerlite.ErrorResponse
	if errors.As(err, &errResp) {
		statusCode := errResp.Response.StatusCode

		switch {
		case statusCode == http.StatusUnprocessableEntity:
			return email.NewInvalidEmailError("mailerlite validation error: "+errResp.Message, err)
		case statusCode == http.StatusNotFound:
			return email.NewValidationError("mailerlite resource not found: "+errResp.Message, err)
		case statusCode >= 500:
			return email.NewServiceError("mailerlite service error", err)
		default:
			return email.NewUnknownError(fmt.Sprintf("mailerlite error (HTTP %d): %s", statusCode, errResp.Message), err)
		}
	}

	return email.NewUnknownError("mailerlite error", err)
}

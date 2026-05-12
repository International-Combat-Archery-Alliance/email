package mailerlite

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/International-Combat-Archery-Alliance/email"
	"github.com/mailerlite/mailerlite-go"
)

type mockSubscriberClient struct {
	upsertFunc func(ctx context.Context, subscriber *mailerlite.UpsertSubscriber) (*mailerlite.RootSubscriber, *mailerlite.Response, error)
}

func (m *mockSubscriberClient) Upsert(ctx context.Context, subscriber *mailerlite.UpsertSubscriber) (*mailerlite.RootSubscriber, *mailerlite.Response, error) {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx, subscriber)
	}
	return &mailerlite.RootSubscriber{Data: mailerlite.Subscriber{ID: "sub-123", Email: subscriber.Email}}, nil, nil
}

type mockGroupClient struct {
	listFunc   func(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error)
	createFunc func(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error)
	assignFunc func(ctx context.Context, groupID, subscriberID string) (*mailerlite.RootGroup, *mailerlite.Response, error)
}

func (m *mockGroupClient) List(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, options)
	}
	return &mailerlite.RootGroups{Data: []mailerlite.Group{}}, nil, nil
}

func (m *mockGroupClient) Create(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
	if m.createFunc != nil {
		return m.createFunc(ctx, groupName)
	}
	return &mailerlite.RootGroup{Data: mailerlite.Group{ID: "grp-456", Name: groupName}}, nil, nil
}

func (m *mockGroupClient) Assign(ctx context.Context, groupID, subscriberID string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
	if m.assignFunc != nil {
		return m.assignFunc(ctx, groupID, subscriberID)
	}
	return &mailerlite.RootGroup{}, nil, nil
}

func TestCreateGroup_Success(t *testing.T) {
	mockGroup := &mockGroupClient{
		createFunc: func(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
			return &mailerlite.RootGroup{Data: mailerlite.Group{ID: "grp-abc", Name: groupName}}, nil, nil
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	id, err := manager.CreateGroup(context.Background(), "Test Group")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "grp-abc" {
		t.Errorf("expected group ID 'grp-abc', got %q", id)
	}
}

func TestAddSubscriberToGroup_Success(t *testing.T) {
	mockSub := &mockSubscriberClient{
		upsertFunc: func(ctx context.Context, subscriber *mailerlite.UpsertSubscriber) (*mailerlite.RootSubscriber, *mailerlite.Response, error) {
			return &mailerlite.RootSubscriber{Data: mailerlite.Subscriber{ID: "sub-xyz", Email: subscriber.Email}}, nil, nil
		},
	}
	mockGroup := &mockGroupClient{}
	manager := NewMailerLiteManagerWithClients(mockSub, mockGroup)

	err := manager.AddSubscriberToGroup(context.Background(), "user@example.com", "Test User", "grp-456")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAddSubscriberToGroup_UpsertError(t *testing.T) {
	mockSub := &mockSubscriberClient{
		upsertFunc: func(ctx context.Context, subscriber *mailerlite.UpsertSubscriber) (*mailerlite.RootSubscriber, *mailerlite.Response, error) {
			return nil, nil, &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusUnprocessableEntity},
				Message:  "invalid email",
			}
		},
	}
	manager := NewMailerLiteManagerWithClients(mockSub, &mockGroupClient{})

	err := manager.AddSubscriberToGroup(context.Background(), "invalid", "Test", "grp-456")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var emailErr *email.Error
	if !errors.As(err, &emailErr) {
		t.Fatalf("expected email.Error, got %T", err)
	}
}

func TestAddSubscriberToGroup_AssignError(t *testing.T) {
	mockSub := &mockSubscriberClient{}
	mockGroup := &mockGroupClient{
		assignFunc: func(ctx context.Context, groupID, subscriberID string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
			return nil, nil, &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusNotFound},
				Message:  "group not found",
			}
		},
	}
	manager := NewMailerLiteManagerWithClients(mockSub, mockGroup)

	err := manager.AddSubscriberToGroup(context.Background(), "user@example.com", "Test", "bad-group")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var emailErr *email.Error
	if !errors.As(err, &emailErr) {
		t.Fatalf("expected email.Error, got %T", err)
	}
}

func TestCreateGroup_Error(t *testing.T) {
	mockGroup := &mockGroupClient{
		createFunc: func(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
			return nil, nil, &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusInternalServerError},
				Message:  "internal error",
			}
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	_, err := manager.CreateGroup(context.Background(), "Test")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var emailErr *email.Error
	if !errors.As(err, &emailErr) {
		t.Fatalf("expected email.Error, got %T", err)
	}
}

func TestFindOrCreateGroup_Found(t *testing.T) {
	mockGroup := &mockGroupClient{
		listFunc: func(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error) {
			return &mailerlite.RootGroups{Data: []mailerlite.Group{{ID: "grp-existing", Name: "Test Group"}}}, nil, nil
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	id, err := manager.FindOrCreateGroup(context.Background(), "Test Group")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "grp-existing" {
		t.Errorf("expected group ID 'grp-existing', got %q", id)
	}
}

func TestFindOrCreateGroup_NotFound(t *testing.T) {
	mockGroup := &mockGroupClient{
		listFunc: func(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error) {
			return &mailerlite.RootGroups{Data: []mailerlite.Group{}}, nil, nil
		},
		createFunc: func(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
			return &mailerlite.RootGroup{Data: mailerlite.Group{ID: "grp-new", Name: groupName}}, nil, nil
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	id, err := manager.FindOrCreateGroup(context.Background(), "New Group")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "grp-new" {
		t.Errorf("expected group ID 'grp-new', got %q", id)
	}
}

func TestFindOrCreateGroup_ListError(t *testing.T) {
	mockGroup := &mockGroupClient{
		listFunc: func(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error) {
			return nil, nil, &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusInternalServerError},
				Message:  "internal error",
			}
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	_, err := manager.FindOrCreateGroup(context.Background(), "Test")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var emailErr *email.Error
	if !errors.As(err, &emailErr) {
		t.Fatalf("expected email.Error, got %T", err)
	}
}

func TestFindOrCreateGroup_CreateErrorAfterList(t *testing.T) {
	mockGroup := &mockGroupClient{
		listFunc: func(ctx context.Context, options *mailerlite.ListGroupOptions) (*mailerlite.RootGroups, *mailerlite.Response, error) {
			return &mailerlite.RootGroups{Data: []mailerlite.Group{}}, nil, nil
		},
		createFunc: func(ctx context.Context, groupName string) (*mailerlite.RootGroup, *mailerlite.Response, error) {
			return nil, nil, &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusInternalServerError},
				Message:  "create failed",
			}
		},
	}
	manager := NewMailerLiteManagerWithClients(&mockSubscriberClient{}, mockGroup)

	_, err := manager.FindOrCreateGroup(context.Background(), "Test")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var emailErr *email.Error
	if !errors.As(err, &emailErr) {
		t.Fatalf("expected email.Error, got %T", err)
	}
}

func TestMapMailerLiteError(t *testing.T) {
	tests := []struct {
		name          string
		err           error
		expectedError string
	}{
		{
			name:          "authentication error",
			err:           &mailerlite.AuthError{},
			expectedError: string(email.REASON_UNVERIFIED_DOMAIN),
		},
		{
			name: "rate limit error",
			err: &mailerlite.RateLimitError{
				Response: &http.Response{StatusCode: http.StatusForbidden},
				Message:  "rate limited",
			},
			expectedError: string(email.REASON_RATE_LIMITED),
		},
		{
			name: "validation error",
			err: &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusUnprocessableEntity},
				Message:  "invalid",
			},
			expectedError: string(email.REASON_INVALID_EMAIL),
		},
		{
			name: "not found error",
			err: &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusNotFound},
				Message:  "not found",
			},
			expectedError: string(email.REASON_VALIDATION_ERROR),
		},
		{
			name: "service error",
			err: &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusInternalServerError},
				Message:  "internal error",
			},
			expectedError: string(email.REASON_SERVICE_ERROR),
		},
		{
			name: "unknown SDK error",
			err: &mailerlite.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusBadRequest},
				Message:  "bad request",
			},
			expectedError: string(email.REASON_UNKNOWN),
		},
		{
			name:          "non-sdk error",
			err:           errors.New("random error"),
			expectedError: string(email.REASON_UNKNOWN),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mapped := mapMailerLiteError(tt.err)
			var emailErr *email.Error
			if !errors.As(mapped, &emailErr) {
				t.Fatalf("expected email.Error, got %T", mapped)
			}
			if string(emailErr.Reason) != tt.expectedError {
				t.Errorf("expected reason %q, got %q", tt.expectedError, emailErr.Reason)
			}
		})
	}
}

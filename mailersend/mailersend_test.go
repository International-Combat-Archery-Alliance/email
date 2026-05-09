package mailersend

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/International-Combat-Archery-Alliance/email"
	"github.com/mailersend/mailersend-go"
)

type mockMailerSendClient struct {
	sendFunc func(ctx context.Context, message *mailersend.Message) (*mailersend.Response, error)
}

func (m *mockMailerSendClient) Send(ctx context.Context, message *mailersend.Message) (*mailersend.Response, error) {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, message)
	}
	return &mailersend.Response{}, nil
}

func TestSendEmail_Success(t *testing.T) {
	tests := []struct {
		name string
		e    email.Email
	}{
		{
			name: "valid email with HTML and text body",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test Subject",
				HTMLBody:    "<h1>Hello</h1>",
				TextBody:    "Hello",
			},
		},
		{
			name: "valid email with only HTML body",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test Subject",
				HTMLBody:    "<h1>Hello</h1>",
			},
		},
		{
			name: "valid email with only text body",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test Subject",
				TextBody:    "Hello",
			},
		},
		{
			name: "valid email with CC and BCC",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses:  []string{"recipient@example.com"},
				CCAddresses:  []string{"cc@example.com"},
				BCCAddresses: []string{"bcc@example.com"},
				Subject:      "Test Subject",
				HTMLBody:     "<h1>Hello</h1>",
			},
		},
		{
			name: "valid email with reply-to",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses:      []string{"recipient@example.com"},
				ReplyToAddresses: []string{"replyto@example.com"},
				Subject:          "Test Subject",
				TextBody:         "Hello",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockMailerSendClient{}
			sender := NewMailerSendSenderWithClient(mock)
			err := sender.SendEmail(context.Background(), tt.e)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestSendEmail_ValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		e    email.Email
	}{
		{
			name: "missing from address",
			e: email.Email{
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test",
				HTMLBody:    "<h1>Hello</h1>",
			},
		},
		{
			name: "missing recipients",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				Subject:     "Test",
				HTMLBody:    "<h1>Hello</h1>",
			},
		},
		{
			name: "missing subject",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				HTMLBody:    "<h1>Hello</h1>",
			},
		},
		{
			name: "missing body",
			e: email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockMailerSendClient{}
			sender := NewMailerSendSenderWithClient(mock)
			err := sender.SendEmail(context.Background(), tt.e)
			if err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}

func TestSendEmail_ErrorMapping(t *testing.T) {
	tests := []struct {
		name          string
		sendErr       error
		expectedError string
	}{
		{
			name:          "authentication error",
			sendErr:       &mailersend.AuthError{},
			expectedError: string(email.REASON_UNVERIFIED_DOMAIN),
		},
		{
			name: "rate limit error",
			sendErr: &mailersend.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusTooManyRequests},
				Message:  "rate limit exceeded",
			},
			expectedError: string(email.REASON_RATE_LIMITED),
		},
		{
			name: "validation error",
			sendErr: &mailersend.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusUnprocessableEntity},
				Message:  "invalid email",
			},
			expectedError: string(email.REASON_INVALID_EMAIL),
		},
		{
			name: "service error",
			sendErr: &mailersend.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusInternalServerError},
				Message:  "internal error",
			},
			expectedError: string(email.REASON_SERVICE_ERROR),
		},
		{
			name: "unknown SDK error",
			sendErr: &mailersend.ErrorResponse{
				Response: &http.Response{StatusCode: http.StatusBadRequest},
				Message:  "bad request",
			},
			expectedError: string(email.REASON_UNKNOWN),
		},
		{
			name:          "non-sdk error",
			sendErr:       errors.New("some random error"),
			expectedError: string(email.REASON_UNKNOWN),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockMailerSendClient{
				sendFunc: func(ctx context.Context, message *mailersend.Message) (*mailersend.Response, error) {
					return nil, tt.sendErr
				},
			}
			sender := NewMailerSendSenderWithClient(mock)
			err := sender.SendEmail(context.Background(), email.Email{
				From: email.Address{Address: "sender@example.com"},
				ToAddresses: []string{"recipient@example.com"},
				Subject:     "Test",
				HTMLBody:    "<h1>Hello</h1>",
			})

			var emailErr *email.Error
			if !errors.As(err, &emailErr) {
				t.Errorf("expected email.Error, got %T: %v", err, err)
				return
			}
			if string(emailErr.Reason) != tt.expectedError {
				t.Errorf("expected reason %q, got %q", tt.expectedError, emailErr.Reason)
			}
		})
	}
}

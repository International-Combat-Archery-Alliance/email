package mailersend

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"

	"github.com/International-Combat-Archery-Alliance/email"
	"github.com/mailersend/mailersend-go"
)

var _ email.Sender = &MailerSendSender{}

type mailerSendTransport interface {
	Send(ctx context.Context, message *mailersend.Message) (*mailersend.Response, error)
}

type MailerSendSender struct {
	client mailerSendTransport
}

type MailerSendOption func(*mailersend.Mailersend)

func WithHTTPClient(c *http.Client) MailerSendOption {
	return func(ms *mailersend.Mailersend) {
		ms.SetClient(c)
	}
}

func NewMailerSendSender(apiKey string, opts ...MailerSendOption) *MailerSendSender {
	ms := mailersend.NewMailersend(apiKey)
	for _, opt := range opts {
		opt(ms)
	}
	return &MailerSendSender{client: ms}
}

func NewMailerSendSenderWithClient(client mailerSendTransport) *MailerSendSender {
	return &MailerSendSender{client: client}
}

func (m *MailerSendSender) SendEmail(ctx context.Context, e email.Email) error {
	if err := validateEmail(e); err != nil {
		return err
	}

	message := emailToMessage(e)

	_, err := m.client.Send(ctx, message)
	if err != nil {
		return mapMailerSendError(err)
	}

	return nil
}

func emailToMessage(e email.Email) *mailersend.Message {
	msg := &mailersend.Message{}

	msg.SetFrom(mailersend.From{Name: e.From.Name, Email: e.From.Address})
	msg.SetSubject(e.Subject)

	recipients := make([]mailersend.Recipient, len(e.ToAddresses))
	for i, addr := range e.ToAddresses {
		recipients[i] = mailersend.Recipient{Email: addr}
	}
	msg.SetRecipients(recipients)

	if len(e.CCAddresses) > 0 {
		cc := make([]mailersend.Recipient, len(e.CCAddresses))
		for i, addr := range e.CCAddresses {
			cc[i] = mailersend.Recipient{Email: addr}
		}
		msg.SetCc(cc)
	}

	if len(e.BCCAddresses) > 0 {
		bcc := make([]mailersend.Recipient, len(e.BCCAddresses))
		for i, addr := range e.BCCAddresses {
			bcc[i] = mailersend.Recipient{Email: addr}
		}
		msg.SetBcc(bcc)
	}

	if len(e.ReplyToAddresses) > 0 {
		msg.SetReplyTo(mailersend.ReplyTo{Email: e.ReplyToAddresses[0]})
	}

	if e.HTMLBody != "" {
		msg.SetHTML(e.HTMLBody)
	}
	if e.TextBody != "" {
		msg.SetText(e.TextBody)
	}

	for _, a := range e.Attachments {
		msg.AddAttachment(mailersend.Attachment{
			Filename:    a.FileName,
			Content:     base64.StdEncoding.EncodeToString(a.Content),
			Disposition: mailersend.DispositionAttachment,
		})
	}

	return msg
}

func mapMailerSendError(err error) error {
	var authErr *mailersend.AuthError
	if errors.As(err, &authErr) {
		return email.NewUnverifiedDomainError("mailersend authentication failed", err)
	}

	var errResp *mailersend.ErrorResponse
	if errors.As(err, &errResp) {
		statusCode := errResp.Response.StatusCode

		switch {
		case statusCode == http.StatusTooManyRequests:
			return email.NewRateLimitedError("mailersend rate limit exceeded", err)
		case statusCode == http.StatusUnprocessableEntity:
			return email.NewInvalidEmailError("mailersend validation error: "+errResp.Message, err)
		case statusCode >= 500:
			return email.NewServiceError("mailersend service error", err)
		default:
			return email.NewUnknownError(fmt.Sprintf("mailersend error (HTTP %d): %s", statusCode, errResp.Message), err)
		}
	}

	return email.NewUnknownError("failed to send email via MailerSend", err)
}

func validateEmail(e email.Email) error {
	if e.From.Address == "" {
		return email.NewValidationError("from address is required", nil)
	}
	if len(e.ToAddresses) == 0 && len(e.CCAddresses) == 0 && len(e.BCCAddresses) == 0 {
		return email.NewValidationError("at least one recipient is required", nil)
	}
	if e.Subject == "" {
		return email.NewValidationError("subject is required", nil)
	}
	if e.HTMLBody == "" && e.TextBody == "" {
		return email.NewValidationError("email body is required (HTML or text)", nil)
	}
	return nil
}

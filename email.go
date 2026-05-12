package email

import "context"

type Address struct {
	Name    string
	Address string
}

type Email struct {
	From            Address
	ToAddresses     []string
	CCAddresses      []string
	BCCAddresses     []string
	ReplyToAddresses []string
	Subject          string
	HTMLBody         string
	// The email body for recipients with non-HTML email clients.
	TextBody    string
	Attachments []Attachment
}

type Attachment struct {
	FileName    string
	Content     []byte
	Description string
	// MimeType of the content
	ContentType string
}

type Sender interface {
	SendEmail(ctx context.Context, e Email) error
}

type SubscriberManager interface {
	CreateGroup(ctx context.Context, name string) (groupID string, err error)
	FindOrCreateGroup(ctx context.Context, name string) (groupID string, err error)
	AddSubscriberToGroup(ctx context.Context, email, name, groupID string) error
}

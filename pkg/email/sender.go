package email

import (
	"context"
	"fmt"
	"log"

	"github.com/getbrevo/brevo-go/lib"
)

type EmailSender interface {
	SendVerificationCode(email, code string) error
	SendInviteEmail(email, code string) error
}

type BrevoSender struct {
	client *lib.APIClient
	from   string
}

func NewBrevoSender(apiKey, from string) *BrevoSender {
	cfg := lib.NewConfiguration()
	cfg.AddDefaultHeader("api-key", apiKey)

	client := lib.NewAPIClient(cfg)

	return &BrevoSender{
		client: client,
		from:   from,
	}
}

func (s *BrevoSender) SendInviteEmail(email, code string) error {
	sender := &lib.SendSmtpEmailSender{Name: "AEO Backend", Email: s.from}
	to := []lib.SendSmtpEmailTo{{Email: email}}
	htmlContent := fmt.Sprintf(
		"<h1>You've been invited!</h1>"+
			"<p>Use this code to activate your account and set your password:</p>"+
			"<h2 style='letter-spacing:4px'>%s</h2>"+
			"<p>This code expires in <strong>24 hours</strong>.</p>",
		code,
	)
	emailData := lib.SendSmtpEmail{
		Sender:      sender,
		To:          to,
		HtmlContent: htmlContent,
		Subject:     "You're invited — set your password",
	}
	_, resp, err := s.client.TransactionalEmailsApi.SendTransacEmail(context.Background(), emailData)
	if err != nil {
		log.Printf("Error sending invite email to %s: %v, Response: %v", email, err, resp)
		return err
	}
	return nil
}

func (s *BrevoSender) SendVerificationCode(email, code string) error {
	sender := &lib.SendSmtpEmailSender{
		Name:  "AEO Backend",
		Email: s.from,
	}

	to := []lib.SendSmtpEmailTo{
		{
			Email: email,
		},
	}

	htmlContent := fmt.Sprintf("<h1>Your Verification Code</h1><p>Your code is: <strong>%s</strong></p><p>This code expires in 5 minutes.</p>", code)
	subject := "Verification Code"

	emailData := lib.SendSmtpEmail{
		Sender:      sender,
		To:          to,
		HtmlContent: htmlContent,
		Subject:     subject,
	}

	_, resp, err := s.client.TransactionalEmailsApi.SendTransacEmail(context.Background(), emailData)
	if err != nil {
		log.Printf("Error sending email to %s: %v, Response: %v", email, err, resp)
		return err
	}

	return nil
}

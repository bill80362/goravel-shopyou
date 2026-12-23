package services

import "github.com/goravel/framework/contracts/mail"

type MemberMailSender interface {
	SendEmailVerification(email string, name string, verificationURL string) error
	SendPasswordReset(email string, name string, resetURL string) error
}

type GoravelMemberMailSender struct {
	mailer mail.Mail
}

func NewGoravelMemberMailSender(mailer mail.Mail) *GoravelMemberMailSender {
	return &GoravelMemberMailSender{mailer: mailer}
}

func (s *GoravelMemberMailSender) SendEmailVerification(
	email string,
	name string,
	verificationURL string,
) error {
	return s.mailer.Queue(&memberMail{
		envelope: mail.Envelope{
			Subject: "ShopYou Email 驗證",
			To:      []string{email},
		},
		content: mail.Content{
			Text: name + " 您好，請使用下列連結驗證 Email：\n" + verificationURL,
		},
	})
}

func (s *GoravelMemberMailSender) SendPasswordReset(email string, name string, resetURL string) error {
	return s.mailer.Queue(&memberMail{
		envelope: mail.Envelope{
			Subject: "ShopYou 密碼重設",
			To:      []string{email},
		},
		content: mail.Content{
			Text: name + " 您好，請使用下列連結重設密碼：\n" + resetURL,
		},
	})
}

type memberMail struct {
	envelope mail.Envelope
	content  mail.Content
}

func (m *memberMail) Attachments() []string {
	return nil
}

func (m *memberMail) Content() *mail.Content {
	return &m.content
}

func (m *memberMail) Envelope() *mail.Envelope {
	return &m.envelope
}

func (m *memberMail) Headers() map[string]string {
	return nil
}

func (m *memberMail) Queue() *mail.Queue {
	return nil
}

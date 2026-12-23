package services_test

import (
	"testing"

	"github.com/goravel/framework/contracts/mail"
	"github.com/stretchr/testify/require"

	"goravel/app/services"
)

func TestValidateMemberPassword(t *testing.T) {
	t.Parallel()

	require.NoError(t, services.ValidateMemberPassword("Abcdefg1"))
	for _, password := range []string{
		"Abc12",
		"abcdefgh",
		"12345678",
	} {
		require.Error(t, services.ValidateMemberPassword(password), password)
	}
}

func TestGoravelMemberMailSenderBuildsSafeMessages(t *testing.T) {
	t.Parallel()

	mailer := &recordingMail{}
	sender := services.NewGoravelMemberMailSender(mailer)
	require.NoError(t, sender.SendEmailVerification(
		"member@example.test",
		"測試會員",
		"https://shop.example.test/verify/token-value",
	))

	require.Len(t, mailer.queued, 1)
	message := mailer.queued[0]
	require.Equal(t, []string{"member@example.test"}, message.Envelope().To)
	require.Contains(t, message.Envelope().Subject, "驗證")
	require.Contains(t, message.Content().Text, "測試會員")
	require.Contains(t, message.Content().Text, "https://shop.example.test/verify/token-value")
}

type recordingMail struct {
	queued []mail.Mailable
}

func (r *recordingMail) Attach([]string) mail.Mail           { return r }
func (r *recordingMail) Bcc([]string) mail.Mail              { return r }
func (r *recordingMail) Cc([]string) mail.Mail               { return r }
func (r *recordingMail) Content(mail.Content) mail.Mail      { return r }
func (r *recordingMail) From(mail.Address) mail.Mail         { return r }
func (r *recordingMail) Headers(map[string]string) mail.Mail { return r }
func (r *recordingMail) Queue(messages ...mail.Mailable) error {
	r.queued = append(r.queued, messages...)
	return nil
}
func (r *recordingMail) Send(...mail.Mailable) error { return nil }
func (r *recordingMail) Subject(string) mail.Mail    { return r }
func (r *recordingMail) To([]string) mail.Mail       { return r }

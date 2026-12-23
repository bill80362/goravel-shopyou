package testutil

type MemberMailMessage struct {
	Email string
	Name  string
	URL   string
}

type RecordingMemberMailSender struct {
	Verifications  []MemberMailMessage
	PasswordResets []MemberMailMessage
}

func (s *RecordingMemberMailSender) SendEmailVerification(
	email string,
	name string,
	verificationURL string,
) error {
	s.Verifications = append(s.Verifications, MemberMailMessage{
		Email: email,
		Name:  name,
		URL:   verificationURL,
	})
	return nil
}

func (s *RecordingMemberMailSender) SendPasswordReset(email string, name string, resetURL string) error {
	s.PasswordResets = append(s.PasswordResets, MemberMailMessage{
		Email: email,
		Name:  name,
		URL:   resetURL,
	})
	return nil
}

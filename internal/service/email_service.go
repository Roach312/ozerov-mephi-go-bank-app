package service

import (
	"crypto/tls"
	"fmt"

	gomail "github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

// EmailService sends notification emails over SMTP, falling back to console
// logging when SMTP is not configured.
type EmailService struct {
	host    string
	port    int
	user    string
	pass    string
	from    string
	enabled bool
	log     *logrus.Logger
}

// NewEmailService constructs an EmailService.
func NewEmailService(host string, port int, user, pass, from string, enabled bool, log *logrus.Logger) *EmailService {
	return &EmailService{
		host:    host,
		port:    port,
		user:    user,
		pass:    pass,
		from:    from,
		enabled: enabled,
		log:     log,
	}
}

// Send dispatches an HTML email, or logs it when SMTP is disabled.
func (s *EmailService) Send(to, subject, htmlBody string) error {
	if !s.enabled {
		s.log.WithFields(logrus.Fields{
			"to":      to,
			"subject": subject,
		}).Info("SMTP not configured - email logged instead of sent")
		return nil
	}

	m := gomail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	d := gomail.NewDialer(s.host, s.port, s.user, s.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         s.host,
		InsecureSkipVerify: false,
	}

	if err := d.DialAndSend(m); err != nil {
		s.log.WithError(err).Error("SMTP send failed")
		return fmt.Errorf("email sending failed")
	}
	s.log.WithField("to", to).Info("email sent")
	return nil
}

// SendPaymentNotification notifies a user of a successful credit payment.
func (s *EmailService) SendPaymentNotification(to string, amount float64) error {
	body := fmt.Sprintf(`
        <h1>Спасибо за оплату!</h1>
        <p>Платеж по кредиту проведен.</p>
        <p>Сумма: <strong>%.2f RUB</strong></p>
        <small>Это автоматическое уведомление</small>
    `, amount)
	return s.Send(to, "Платеж по кредиту проведен", body)
}

// SendOverdueNotification notifies a user that a payment failed and a penalty
// was applied.
func (s *EmailService) SendOverdueNotification(to string, amount, penalty float64) error {
	body := fmt.Sprintf(`
        <h1>Недостаточно средств</h1>
        <p>Не удалось списать платеж по кредиту на сумму <strong>%.2f RUB</strong>.</p>
        <p>Начислен штраф: <strong>%.2f RUB</strong>.</p>
        <small>Это автоматическое уведомление</small>
    `, amount, penalty)
	return s.Send(to, "Просрочка платежа по кредиту", body)
}

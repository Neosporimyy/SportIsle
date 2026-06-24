package service

import (
	"SGRS/internal/domain"
	"SGRS/pkg/email"
	"bytes"
	"fmt"
	"text/template"
)

type EmailService struct {
	sender email.Sender
}

func NewEmailService(sender email.Sender) *EmailService {
	return &EmailService{sender: sender}
}

func (s *EmailService) SendWelcome(toEmail, userName string) error {
	body, err := s.renderTemplate("templates/email/welcome.html", map[string]string{
		"Name": userName,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Добро пожаловать в SportIsle!",
		Body:    body,
	})
}

func (s *EmailService) ConfirmEmail(toEmail, code string) error {
	body, err := s.renderTemplate("templates/email/confirm_email.html", map[string]string{
		"Code": code,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Подтверждение email-адреса в SportIsle",
		Body:    body,
	})

}

func (s *EmailService) ForgotPassword(toEmail string, code string) error {
	body, err := s.renderTemplate("templates/email/forgot-password.html", map[string]string{
		"Code": code,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Сбросить пароль",
		Body:    body,
	})
}

func (s *EmailService) ApproveApplication(toEmail string, name, tempPassword string) error {
	body, err := s.renderTemplate("templates/email/approve_application.html", map[string]string{
		"Name":         name,
		"Email":        toEmail,
		"TempPassword": tempPassword,
	})
	if err != nil {
		return domain.NewInternal(err)
	}
	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваша зявка успешно одобрена в SportIsle",
		Body:    body,
	})
}

func (s *EmailService) RejectApplication(toEmail, reason string) error {
	body, err := s.renderTemplate("templates/email/reject_application.html", map[string]string{
		"Reason": reason,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваша заявка отклонена в SportIsle",
		Body:    body,
	})

}

func (s *EmailService) SendBooking(toEmail string, booking domain.Booking) error {
	body, err := s.renderTemplate("templates/email/send_booking.html", map[string]interface{}{
		"VenueName":            booking.VenueName,
		"StartTime":            booking.StartTime.Format("02.01.2006, 15:04"),
		"EnadTime":             booking.EndTime.Format("02.01.2006, 15:04"),
		"NumberOfParticipants": booking.NumberOfParticipants,
		"TotalPrice":           fmt.Sprintf("%d ₽", booking.TotalPrice),
		"BookingNumber":        booking.BookingNumber,
		"Status":               booking.Status,
		"CreatedAt":            booking.CreatedAt.Format("02.01.2006"),
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваше бронирование успешно создано на SportIsle",
		Body:    body,
	})
}

func (s *EmailService) CancelBooking(toEmail, reason string) error {
	body, err := s.renderTemplate("templates/email/cancel_booking.html", map[string]string{
		"Reason": reason,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваша бронирование отменено в SportIsle",
		Body:    body,
	})

}

func (s *EmailService) ConfirmVenue(toEmail string, venueName string) error {
	body, err := s.renderTemplate("templates/email/confirm_venue.html", map[string]string{
		"Name": venueName,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваша площадка подтверждена! И успешно размещена на SportIsle",
		Body:    body,
	})
}

func (s *EmailService) RejectVenue(toEmail, reason string) error {
	body, err := s.renderTemplate("templates/email/reject_venue.html", map[string]string{
		"Reason": reason,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: "Ваша площадка отменена",
		Body:    body,
	})

}

func (s *EmailService) SendReview(toEmail string, name, venue_name string, comment string) error {
	body, err := s.renderTemplate("templates/email/send_review.html", map[string]string{
		"Name":       name,
		"Venue_name": venue_name,
		"Comment":    comment,
	})
	if err != nil {
		return domain.NewInternal(err)
	}
	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: fmt.Sprintf("Новый отзыв на вашей площадке %s", venue_name),
		Body:    body,
	})
}

func (s *EmailService) SendReplyReview(toEmail, comment, venueName string) error {
	body, err := s.renderTemplate("templates/email/send_reply_review.html", map[string]string{
		"Comment": comment,
	})
	if err != nil {
		return domain.NewInternal(err)
	}

	return s.sender.Send(email.SendEmailInput{
		To:      toEmail,
		Subject: fmt.Sprintf("Ответ на ваш отзыв о площадке %s", venueName),
		Body:    body,
	})
}

func (s *EmailService) renderTemplate(templatePath string, data interface{}) (string, error) {
	t, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", domain.NewInternal(err)
	}

	var buf bytes.Buffer
	if err = t.Execute(&buf, data); err != nil {
		return "", domain.NewInternal(err)
	}

	return buf.String(), nil
}

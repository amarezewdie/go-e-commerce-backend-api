package smsmanger

import "github.com/rs/zerolog/log"

type SmsService interface {
	SendSMS(phoneNumber, message string) error
}

type smsService struct {
}

func NewSmsService() SmsService {
	return &smsService{}
}

func (s *smsService) SendSMS(phoneNumber, message string) error {
	log.Info().Msgf("Sending SMS to %s: %s", phoneNumber, message)
	return nil
}
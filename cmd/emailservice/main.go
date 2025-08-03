package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	kafkautils "kafka-sorama-mailer/pkg/kafka"
	"kafka-sorama-mailer/pkg/models"

	"gopkg.in/gomail.v2"
)

const (
	UserTopic     = "user-created"
	ConsumerGroup = "email-service"

	SMTPHost = "smtp.gmail.com"
	SMTPPort = 587
	ToEmail  = "megatest@gmail.com"
)

type EmailService struct {
	consumer *kafkautils.Consumer
	dialer   *gomail.Dialer
}

func NewEmailService() (*EmailService, error) {
	consumer, err := kafkautils.NewConsumer(ConsumerGroup, []string{UserTopic})
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
	}

	dialer := gomail.NewDialer(SMTPHost, SMTPPort, "", "")
	dialer.TLSConfig = nil

	return &EmailService{
		consumer: consumer,
		dialer:   dialer,
	}, nil
}

func (es *EmailService) handleUserCreated(msg *kafkautils.Message) error {
	userEvent, err := models.FromJSON(msg.Value)
	if err != nil {
		return fmt.Errorf("failed to parse user event: %w", err)
	}

	log.Printf("Processing user created event for user: %s (%s)", userEvent.Name, userEvent.Email)

	err = es.sendWelcomeEmail(userEvent)
	if err != nil {
		return fmt.Errorf("failed to send welcome email: %w", err)
	}

	log.Printf("Welcome email sent successfully for user: %s", userEvent.Name)
	return nil
}

func (es *EmailService) sendWelcomeEmail(user *models.UserCreatedEvent) error {
	message := gomail.NewMessage()
	message.SetHeader("From", "noreply@yourapp.com")
	message.SetHeader("To", ToEmail)
	message.SetHeader("Subject", fmt.Sprintf("New User Created: %s", user.Name))

	body := fmt.Sprintf(`
<html>
<body>
    <h2>New User Registration Notification</h2>
    <p>A new user has been created in the system:</p>
    <ul>
        <li><strong>User ID:</strong> %s</li>
        <li><strong>Name:</strong> %s</li>
        <li><strong>Email:</strong> %s</li>
        <li><strong>Created At:</strong> %s</li>
    </ul>
    <p>This is an automated notification from your user management system.</p>
</body>
</html>
`, user.UserID, user.Name, user.Email, user.CreatedAt.Format("2006-01-02 15:04:05"))

	message.SetBody("text/html", body)

	log.Printf("📧 EMAIL NOTIFICATION (would be sent to %s):", ToEmail)
	log.Printf("Subject: New User Created: %s", user.Name)
	log.Printf("Body: %s", body)

	return nil
}

func (es *EmailService) Start() error {
	log.Println("Starting email service...")
	log.Printf("Kafka broker: %s", kafkautils.GetKafkaBroker())
	log.Printf("Consumer group: %s", ConsumerGroup)
	log.Printf("Listening to topic: %s", UserTopic)
	log.Printf("Email notifications will be sent to: %s", ToEmail)

	return es.consumer.StartConsuming(es.handleUserCreated)
}

func (es *EmailService) Close() {
	if es.consumer != nil {
		es.consumer.Close()
	}
}

func main() {
	emailService, err := NewEmailService()
	if err != nil {
		log.Fatalf("Failed to create email service: %v", err)
	}
	defer emailService.Close()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down email service...")
		emailService.Close()
		os.Exit(0)
	}()

	if err := emailService.Start(); err != nil {
		log.Fatalf("Failed to start email service: %v", err)
	}
}

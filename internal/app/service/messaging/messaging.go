package messaging

// Message represents a generic message that can be sent via email or SMS
type Message struct {
	To      string
	Subject string
	Body    string
}

// EmailService defines the interface for sending emails
type EmailService interface {
	Send(message Message) error
	SendAsync(message Message) error
}

// SMSService defines the interface for sending SMS messages
type SMSService interface {
	Send(message Message) error
	SendAsync(message Message) error
}

// MessageQueue represents a queue for async message processing
type MessageQueue struct {
	emailQueue chan Message
	smsQueue   chan Message
	emailSvc   EmailService
	smsSvc     SMSService
}

// NewMessageQueue creates a new message queue
func NewMessageQueue(emailSvc EmailService, smsSvc SMSService, queueSize int) *MessageQueue {
	return &MessageQueue{
		emailQueue: make(chan Message, queueSize),
		smsQueue:   make(chan Message, queueSize),
		emailSvc:   emailSvc,
		smsSvc:     smsSvc,
	}
}

// Start starts the message queue workers
func (mq *MessageQueue) Start(workers int) {
	// Start email workers
	for i := 0; i < workers; i++ {
		go func() {
			for msg := range mq.emailQueue {
				_ = mq.emailSvc.Send(msg)
			}
		}()

		// Start SMS workers
		go func() {
			for msg := range mq.smsQueue {
				_ = mq.smsSvc.Send(msg)
			}
		}()
	}
}

// QueueEmail adds an email to the queue
func (mq *MessageQueue) QueueEmail(message Message) error {
	select {
	case mq.emailQueue <- message:
		return nil
	default:
		return ErrQueueFull
	}
}

// QueueSMS adds an SMS to the queue
func (mq *MessageQueue) QueueSMS(message Message) error {
	select {
	case mq.smsQueue <- message:
		return nil
	default:
		return ErrQueueFull
	}
}

// Errors
var (
	ErrQueueFull = NewMessagingError("queue is full")
)

// MessagingError represents an error in the messaging service
type MessagingError struct {
	message string
}

func (e *MessagingError) Error() string {
	return e.message
}

func NewMessagingError(message string) *MessagingError {
	return &MessagingError{message: message}
}

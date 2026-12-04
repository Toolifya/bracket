package mail

import (
	"context"
	"sync"
)

// MemoryMailer records validated messages in memory.
type MemoryMailer struct {
	mu       sync.RWMutex
	messages []Message
}

// NewMemoryMailer creates an empty recording mailer.
func NewMemoryMailer() *MemoryMailer {
	return &MemoryMailer{}
}

// Send validates and records message.
func (m *MemoryMailer) Send(ctx context.Context, message Message) error {
	if m == nil {
		return ErrNilMailer
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if _, err := Build(message); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, cloneMessage(message))
	return nil
}

// Messages returns a deep copy of recorded messages.
func (m *MemoryMailer) Messages() []Message {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	messages := make([]Message, len(m.messages))
	for index, message := range m.messages {
		messages[index] = cloneMessage(message)
	}
	return messages
}

// Clear removes recorded messages.
func (m *MemoryMailer) Clear() {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = nil
}

func cloneMessage(message Message) Message {
	clone := message
	clone.To = append([]string(nil), message.To...)
	clone.Cc = append([]string(nil), message.Cc...)
	clone.Bcc = append([]string(nil), message.Bcc...)
	if message.Headers != nil {
		clone.Headers = make(map[string]string, len(message.Headers))
		for key, value := range message.Headers {
			clone.Headers[key] = value
		}
	}
	return clone
}

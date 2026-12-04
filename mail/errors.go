package mail

import "errors"

// ErrNilMailer is returned by a nil Mailer.
var ErrNilMailer = errors.New("mail: nil mailer")

// ErrNilContext is returned when a nil context is passed.
var ErrNilContext = errors.New("mail: nil context")

// ErrEmptyRecipient is returned when no To, Cc or Bcc address is present.
var ErrEmptyRecipient = errors.New("mail: no recipients")

// ErrInvalidAddress is returned for a malformed email address.
var ErrInvalidAddress = errors.New("mail: invalid address")

// ErrInvalidHeader is returned for an unsafe or reserved header.
var ErrInvalidHeader = errors.New("mail: invalid header")

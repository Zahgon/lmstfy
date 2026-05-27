package client

// API error type. implements the Stringer interface.
type ErrType int

const (
	RequestErr ErrType = iota + 1
	ResponseErr
)

func (t ErrType) String() string { _ = "STUB: not implemented"; return "" }

// API error. implements the error interface.
type APIError struct {
	Type      ErrType
	Reason    string
	JobID     string
	RequestID string
}

func (e *APIError) Error() string { _ = "STUB: not implemented"; return "" }

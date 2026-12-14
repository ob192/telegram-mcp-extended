package contracts

import "time"

// Audit is the API of the audit module. The kernel's tool wrapper calls it
// after every write or destructive tool call.
type Audit interface {
	RecordToolCall(ToolCall)
}

// ToolCall describes one finished tool call. Args are the tool's arguments as
// the caller sent them; implementations that store anything must not keep
// message text (the audit log stores a hash).
type ToolCall struct {
	Tool string
	Tier string
	Args any
	Err  error
	At   time.Time
}

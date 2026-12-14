// Package audit is the audit module: it records every write and destructive
// tool call of an account, with the target chat and a hash of the arguments.
//
// It owns no tools. It implements contracts.Audit, which the kernel calls
// after every write or destructive tool call.
package audit

import (
	"database/sql"

	"github.com/chaindead/telegram-mcp/internal/contracts"
)

// Module is the audit module of one account.
type Module struct {
	log *AuditLog
}

var _ contracts.Audit = (*Module)(nil)

// New opens the account's audit log.
func New(db *sql.DB, account string) (*Module, error) {
	l, err := newAuditLog(db, account)
	if err != nil {
		return nil, err
	}
	return &Module{log: l}, nil
}

// RecordToolCall implements contracts.Audit.
func (m *Module) RecordToolCall(e contracts.ToolCall) {
	m.log.Record(e.Tool, e.Tier, e.Args, e.Err)
}

// Log is the account's audit log.
func (m *Module) Log() *AuditLog { return m.log }

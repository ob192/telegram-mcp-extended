// Package contacts is the contacts module: your address book, blocked users,
// phone lookups and local contact aliases.
//
// It implements contracts.Contacts, which the kernel calls so every tool that
// takes a chat name accepts an alias.
package contacts

import (
	"fmt"

	"github.com/chaindead/telegram-mcp/internal/contracts"
	"github.com/chaindead/telegram-mcp/internal/kernel"
)

// Module is the contacts module of one account.
type Module struct {
	*kernel.Client

	aliases  *AliasStore
	phones   *phoneCap
	contacts contactsCache
}

// New opens the account's aliases and phone lookup log and answers alias
// queries on the account's bus.
func New(c *kernel.Client) (*Module, error) {
	phones, err := newPhoneCap(c.DB(), c.AccountLabel, DefaultPhoneLookupsPerDay)
	if err != nil {
		return nil, fmt.Errorf("phone lookup log: %w", err)
	}
	aliases, err := newAliasStore(c.DB(), c.AccountLabel)
	if err != nil {
		return nil, fmt.Errorf("contact aliases: %w", err)
	}
	return &Module{Client: c, aliases: aliases, phones: phones}, nil
}

var _ contracts.Contacts = (*Module)(nil)

// ResolveAlias implements contracts.Contacts.
func (c *Module) ResolveAlias(alias string) (string, bool) {
	a, ok := c.aliasesStore().Lookup(alias)
	return a.Chat, ok
}

// Aliases is the account's alias store.
func (c *Module) Aliases() *AliasStore { return c.aliasesStore() }

package contracts

// Contacts is the API of the contacts module. The kernel's name resolver
// calls it so every tool that takes a chat name also accepts a local alias
// set with tg_set_contact_alias.
type Contacts interface {
	// ResolveAlias returns the chat behind a local alias, as
	// usr[id:hash], cht[id] or chn[id:hash], and whether the alias exists.
	ResolveAlias(alias string) (chat string, ok bool)
}

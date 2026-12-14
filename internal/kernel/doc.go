// Package kernel is the shared kernel of every module: one account's
// Telegram connection, session storage, peer cache and name resolution, the
// chat allow/block lists and topic scopes, the send policy, and the tool
// wrapper (tiers, confirm gate, exposure filter).
//
// Modules build on it by embedding *Client. The kernel never imports a
// module: where it needs one (recording tool calls, resolving contact
// aliases) it calls the module's API from internal/contracts, which
// internal/app sets on the Client (Client.Audit, Client.Contacts).
package kernel

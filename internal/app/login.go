package app

import "github.com/chaindead/telegram-mcp/internal/modules/account"

// Login entry points of the account module, for the command line. They run
// before any Account exists, so they are plain functions.
var (
	LoginPhone             = account.Auth
	LoginQR                = account.AuthQR
	LoginBot               = account.AuthBot
	ReadBotToken           = account.ReadBotToken
	RefuseUserLoginOverBot = account.RefuseUserLoginOverBot
)

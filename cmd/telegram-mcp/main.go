// Command telegram-mcp is an MCP server for Telegram.
package main

import (
	"context"
	"os"

	"github.com/chaindead/telegram-mcp/internal/command"
	"github.com/rs/zerolog/log"
)

func main() {
	if err := command.Run(context.Background(), os.Args); err != nil {
		log.Fatal().Msg(err.Error())
	}
}

package app

import (
	"encoding/json"
	"fmt"

	"github.com/chaindead/telegram-mcp/internal/kernel"
	"github.com/chaindead/telegram-mcp/internal/modules/chats"
	"github.com/chaindead/telegram-mcp/internal/modules/messaging"
	"github.com/chaindead/telegram-mcp/internal/modules/realtime"
	"github.com/rs/zerolog/log"
)

// DryRun checks that the account works without changing anything: it reads
// the account, the unread dialogs and, when testUsername is set, that chat's
// history. It never sends, drafts or marks messages as read.
func (acc *Account) DryRun(testUsername string) error {
	answer, err := acc.Account.GetMe(kernel.EmptyArguments{})
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	data, err := json.MarshalIndent(answer, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	log.Info().RawJSON("answer", data).Msg("Check GetMe: OK")

	if acc.Kernel.IsBot() {
		return nil // bots have no dialog list or history to read
	}

	answer, err = acc.Chats.GetDialogs(chats.DialogsArguments{Offset: "", OnlyUnread: true})
	if err != nil {
		return fmt.Errorf("get dialogs: %w", err)
	}

	log.Info().RawJSON("answer", []byte(answer.Content[0].TextContent.Text)).Msg("Check GetDialogs: OK")

	if name := testUsername; name != "" {
		answer, err = acc.Messaging.GetHistory(messaging.HistoryArguments{Name: name})
		if err != nil {
			return fmt.Errorf("get history(%s): %w", name, err)
		}

		log.Info().RawJSON("answer", []byte(answer.Content[0].TextContent.Text)).Msg("Check GetHistory: OK")
	}

	return nil
}

// EnableIncomingFeed starts writing incoming messages to the account's feed file.
func (acc *Account) EnableIncomingFeed() error {
	_, err := acc.Realtime.EnableIncomingFeed(realtime.EnableFeedArguments{})
	return err
}

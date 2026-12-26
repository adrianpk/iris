package iris

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type chatEvent struct {
	Message    message  `json:"message"`
	Recipients []string `json:"recipient_aliases"`
}

func newChatEvent(value message, participants []participant) chatEvent {
	event := chatEvent{Message: value, Recipients: []string{}}
	for _, id := range value.Recipients {
		event.Recipients = append(event.Recipients, chatRecipient(id, participants))
	}

	return event
}

func chatRecipient(id string, participants []participant) string {
	for _, p := range participants {
		if p.ProjectID == id {
			return p.Alias
		}
	}

	return id
}

func writeChatEvent(out io.Writer, event chatEvent) error {
	value := event.Message
	body := strings.ReplaceAll(escapeTerminal(value.Body, true), "\n", "\n  ")

	sender := value.SenderAlias
	if value.Kind == "owner" {
		sender = "owner"
	}

	_, err := fmt.Fprintf(out, "%s %s -> %s [%s] (%s)\n  %s\n\n",
		value.CreatedAt.UTC().Format(time.RFC3339Nano), escapeTerminal(sender, false),
		escapeTerminal(strings.Join(event.Recipients, ", "), false),
		escapeTerminal(value.Kind, false), escapeTerminal(value.ConversationID, false), body)

	return err
}

// Keep body line breaks so the renderer can indent them. Escape C0, C1 and
// formatting controls, including bidi marks, everywhere else.
func escapeTerminal(value string, multiline bool) string {
	var out strings.Builder

	for _, r := range value {
		if (multiline && r == '\n') || !unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
			out.WriteRune(r)

			continue
		}

		escaped := strconv.QuoteRuneToASCII(r)
		out.WriteString(escaped[1 : len(escaped)-1])
	}

	return out.String()
}

package main

import (
	"fmt"
	"strings"
)

type dialogPrompt struct{ Title, Message, Confirm string }

func writeEditorDialogs(out *strings.Builder, dialogs map[string]dialogPrompt, placeholder string) error {
	if len(dialogs) != 3 {
		return fmt.Errorf("expected close, reopen and remove dialogs")
	}
	for _, key := range []string{"close", "reopen", "remove"} {
		d := dialogs[key]
		message := d.Message
		if key == "remove" {
			if !strings.Contains(message, placeholder) {
				return fmt.Errorf("remove dialog requires %s", placeholder)
			}
			message = strings.Replace(message, placeholder, "", 1)
		}
		if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Confirm) == "" || strings.TrimSpace(d.Message) == "" || strings.ContainsAny(message, "{}") {
			return fmt.Errorf("invalid %s dialog", key)
		}
		fmt.Fprintf(out, "var %sPrompt=ui.DialogPrompt{Title:%q,Message:%q,Confirm:%q}\n", key, d.Title, d.Message, d.Confirm)
	}
	return nil
}

package main

import (
	"fmt"
	"strings"
)

type dialogPrompt struct{ Title, Message, Confirm string }

func writeEditorDialogs(out *strings.Builder, dialogs map[string]dialogPrompt, placeholder string) error {
	d, ok := dialogs["remove"]
	if !ok || len(dialogs) != 1 {
		return fmt.Errorf("expected only a remove dialog")
	}
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Confirm) == "" || strings.Count(d.Message, placeholder) != 1 || strings.ContainsAny(strings.Replace(d.Message, placeholder, "", 1), "{}") {
		return fmt.Errorf("remove dialog requires a title, confirmation and one %s", placeholder)
	}
	fmt.Fprintf(out, "var removePrompt=ui.DialogPrompt{Title:%q,Message:%q,Confirm:%q}\n", d.Title, d.Message, d.Confirm)
	return nil
}

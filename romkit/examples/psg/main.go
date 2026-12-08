//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.StartEffect(Effect)
	for {
		sms.WaitVBlank()
		sms.StepEffect()
	}
}

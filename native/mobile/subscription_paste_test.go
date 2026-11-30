package mobile

import "testing"

func TestSubscriptionPasteNormalizesTelegramExport(t *testing.T) {
	pasted := "[30.11.2026 20:54] Example: https\\://vpn.example.test/sub/example\\\u00a0"
	if got := SubscriptionPaste(pasted); got != "https://vpn.example.test/sub/example" {
		t.Fatalf("normalized paste = %q", got)
	}
	config := `{"name":"https://vpn.example.test"}`
	if got := SubscriptionPaste(config); got != config {
		t.Fatalf("configuration changed: %q", got)
	}
}

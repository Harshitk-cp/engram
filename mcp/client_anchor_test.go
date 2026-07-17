package mcp

import "testing"

func TestResolveAnchor(t *testing.T) {
	c := NewClient("http://x", "k", "agent")

	if got := c.ResolveAnchor("explicit"); got != "explicit" {
		t.Fatalf("explicit anchor should win with no default, got %q", got)
	}
	if got := c.ResolveAnchor(""); got != "" {
		t.Fatalf("no default subject → empty, got %q", got)
	}

	c.SetDefaultAnchor("customer-1")
	if got := c.ResolveAnchor(""); got != "customer-1" {
		t.Fatalf("default subject should apply when anchor omitted, got %q", got)
	}
	if got := c.ResolveAnchor("override"); got != "override" {
		t.Fatalf("explicit anchor should override the connection default, got %q", got)
	}
}

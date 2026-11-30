package aprond

import (
	"context"
	"testing"
	"time"

	"github.com/apron-chat/apron-server-go/apron"
)

// A session posts messages with a time in the past: each takes that time as
// its log_id, the room's history holds them in the order of their times,
// also before the room's creation, and a time that is taken moves to the
// next free log_id.
func TestPostedAt(t *testing.T) {
	var bot *Bot
	config := extensionConfig(testExtension{"bridge", func(r *Registrar) (err error) {
		bot, err = r.Bot("bridge", BotOptions{})
		return err
	}})
	_, httpServer := newTestServer(t, config)
	reader := dialTestClient(t, httpServer)
	reader.drain(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	session, err := bot.Connect(SessionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	now, err := session.Post(ctx, "general", "now")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 3, 1, 12, 0, 0, 0, time.UTC)
	second, err := session.Post(ctx, "general", "second", PostedAt(old.Add(time.Minute)))
	if err != nil {
		t.Fatal(err)
	}
	first, err := session.Post(ctx, "general", "first", PostedAt(old))
	if err != nil {
		t.Fatal(err)
	}
	same, err := session.Post(ctx, "general", "same time", PostedAt(old))
	if err != nil {
		t.Fatal(err)
	}
	if first != apron.LogIDAt(old) || same != first+1 || second != apron.LogIDAt(old.Add(time.Minute)) {
		t.Fatalf("message_ids %s, %s, %s", first, same, second)
	}
	later, err := session.Post(ctx, "general", "later", PostedAt(time.Now().Add(time.Hour)))
	if err != nil || later <= now {
		t.Fatalf("a time that is not in the past gave %s after %s: %v", later, now, err)
	}

	messages, err := session.History(ctx, "general", HistoryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, m := range messages {
		if m.Ext[PostedAtKey] != nil {
			t.Fatalf("the time was saved in ext: %s", m.Ext[PostedAtKey])
		}
		texts = append(texts, m.Body.Text)
	}
	want := []string{"first", "same time", "second", "now", "later"}
	if len(texts) != len(want) {
		t.Fatalf("history = %q", texts)
	}
	for i := range want {
		if texts[i] != want[i] {
			t.Fatalf("history = %q, want %q", texts, want)
		}
	}

	// A client's own request cannot set the time.
	_, result := reader.request(t, "message", "m1", map[string]any{
		"room_id": "general", "body": map[string]any{"text": "mine"},
		"ext": map[string]any{PostedAtKey: apron.LogIDAt(old).String()},
	})
	if id, _ := result["message_id"].(string); id <= later.String() {
		t.Fatalf("a client set the time of its message: %v", result)
	}
}

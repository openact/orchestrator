package events

import "testing"

func TestPublishSubscribe(t *testing.T) {
	b := New(8)
	ch, cancel := b.Subscribe()
	defer cancel()

	b.Publish("a", 1)
	ev := <-ch
	if ev.Type != "a" || ev.Seq != 1 || ev.Data != 1 {
		t.Fatalf("got %+v", ev)
	}
}

func TestReplay(t *testing.T) {
	b := New(2)
	b.Publish("a", 1)
	b.Publish("b", 2)
	b.Publish("c", 3)

	replay := b.Replay()
	if len(replay) != 2 {
		t.Fatalf("replay len = %d, want 2", len(replay))
	}
	if replay[0].Type != "b" || replay[1].Type != "c" {
		t.Fatalf("replay = %+v", replay)
	}
}

func TestClients(t *testing.T) {
	b := New(4)
	_, cancel := b.Subscribe()
	if b.Clients() != 1 {
		t.Fatalf("clients = %d, want 1", b.Clients())
	}
	cancel()
	if b.Clients() != 0 {
		t.Fatalf("clients = %d, want 0", b.Clients())
	}
}

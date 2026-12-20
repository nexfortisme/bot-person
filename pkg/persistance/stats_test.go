package persistance

import "testing"

func TestRecordedStats(t *testing.T) {
	testDB(t)
	account(t, "SYSTEM")
	for _, kind := range []string{"12", "13", "16", "34"} {
		if err := RunQuery("INSERT INTO Events (EventUser, EventType) VALUES (?, ?)", nil, "alice", kind); err != nil {
			t.Fatal(err)
		}
	}
	for _, message := range []ConversationMessage{
		{ThreadId: "1", Role: "user", CommandName: "bot", Content: "hello"},
		{ThreadId: "1", Role: "assistant", CommandName: "bot", Content: "hi"},
		{ThreadId: "2", Role: "assistant", CommandName: "image", Content: "edited"},
	} {
		if err := SaveConversationMessage(message); err != nil {
			t.Fatal(err)
		}
	}
	user, err := GetUserStats("alice")
	if err != nil || user.InteractionCount != 4 || user.ChatCount != 2 || user.GoodBotCount != 1 || user.ImageCount != 1 || user.ImageTokens != 10 {
		t.Fatalf("user stats %+v, error %v", user, err)
	}
	other, err := GetUserStats("bob")
	if err != nil || other.InteractionCount != 0 {
		t.Fatalf("other user stats %+v, error %v", other, err)
	}
	bot, err := GetBotStats()
	want := BotStats{Accounts: 2, ChatReplies: 1, ImageEdits: 1, LoggedEvents: 4, LoggedImageRequests: 1}
	if err != nil || bot != want {
		t.Fatalf("bot stats %+v, want %+v, error %v", bot, want, err)
	}
}

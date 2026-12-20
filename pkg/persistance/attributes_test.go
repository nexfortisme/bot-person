package persistance

import (
	attribute "main/pkg/persistance/eums"
	"testing"
)

func TestUpdateEmptyAttribute(t *testing.T) {
	testDB(t)
	for _, value := range []string{"", "custom", "", "changed"} {
		if err := SetUserAttribute("1", attribute.BOT_PREPROMPT, value); err != nil {
			t.Fatal(err)
		}
		got, err := GetUserAttribute("1", attribute.BOT_PREPROMPT)
		if err != nil || got != value {
			t.Fatalf("got %q, want %q, error %v", got, value, err)
		}
	}
	var count int
	if err := RunQuery("SELECT count(*) FROM UserAttributes", &count); err != nil || count != 1 {
		t.Fatalf("expected one attribute row, got %d, error %v", count, err)
	}
}

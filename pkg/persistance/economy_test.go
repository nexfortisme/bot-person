package persistance

import (
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	status "main/pkg/persistance/eums"
)

func testDB(t *testing.T) {
	t.Helper()
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "test.sqlite"))
	pool := GetDB()
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
		dbPool = nil
		once = sync.Once{}
	})
}

func account(t *testing.T, id string) User {
	t.Helper()
	user, err := GetUser(id)
	if err != nil {
		t.Fatal(err)
	}
	return *user
}

func TestTransfer(t *testing.T) {
	testDB(t)
	for _, amount := range []int{-1, 0, 11} {
		if _, err := TransferBotPersonTokens(amount, "a", "b"); err == nil {
			t.Fatalf("accepted amount %d", amount)
		}
	}
	if _, err := TransferBotPersonTokens(2, "a", "a"); err == nil {
		t.Fatal("accepted self-transfer")
	}
	if balance, err := TransferBotPersonTokens(4, "a", "b"); err != nil || balance != 6 {
		t.Fatalf("balance %d, error %v", balance, err)
	}
	if err := RunQuery(`CREATE TRIGGER reject_credit BEFORE UPDATE ON Users WHEN NEW.UserId = 'b'
		BEGIN SELECT RAISE(ABORT, 'credit failed'); END`, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := TransferBotPersonTokens(1, "a", "b"); err == nil {
		t.Fatal("expected transaction failure")
	}
	if a, b := account(t, "a"), account(t, "b"); a.ImageTokens != 6 || b.ImageTokens != 14 {
		t.Fatalf("incorrect balances after rollback: %v %v", a, b)
	}
}

func TestConcurrentSpending(t *testing.T) {
	testDB(t)
	var successes atomic.Int32
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			if _, err := GetUser("a"); err != nil {
				t.Error(err)
				return
			}
			_, err := TransferBotPersonTokens(1, "a", "b")
			if err == nil {
				successes.Add(1)
			} else if !errors.Is(err, ErrInsufficientTokens) {
				t.Error(err)
			}
		})
	}
	group.Wait()
	var count int
	if err := RunQuery("SELECT COUNT(*) FROM Users", &count); err != nil {
		t.Fatal(err)
	}
	a, b := account(t, "a"), account(t, "b")
	if count != 2 || successes.Load() != 10 || a.ImageTokens != 0 || b.ImageTokens != 20 {
		t.Fatalf("%d accounts, %d successes, balances %d and %d", count, successes.Load(), a.ImageTokens, b.ImageTokens)
	}
}

func TestBonus(t *testing.T) {
	testDB(t)
	user := account(t, "a")
	if user.ID == "" {
		t.Fatal("new account missing ID")
	}
	user.BonusStreak = 99
	user.LastBonus = time.Now().Add(-25 * time.Hour).Format(time.RFC3339)
	if !UpdateUser(user) {
		t.Fatal("failed to set streak")
	}
	result, err := GetUserReward("a", ClaimBonus)
	if err != nil || result.Reward < 50 || result.Reward%50 != 0 || result.User.ImageTokens != 10+result.Reward {
		t.Fatalf("day 100 reward: %+v, %v", result, err)
	}
	early, err := GetUserReward("a", ClaimBonus)
	if err != nil || early.Status != status.TOO_EARLY || early.User != result.User {
		t.Fatalf("repeat claim: %+v, %v", early, err)
	}
}

func TestConcurrentBonus(t *testing.T) {
	testDB(t)
	var group sync.WaitGroup
	var claims, reward atomic.Int32
	for range 12 {
		group.Go(func() {
			result, err := GetUserReward("a", ClaimBonus)
			if err != nil {
				t.Error(err)
				return
			}
			if result.Status == status.AVAILABLE {
				claims.Add(1)
				reward.Add(int32(result.Reward))
			} else if result.Status != status.TOO_EARLY {
				t.Errorf("unexpected status %v", result.Status)
			}
		})
	}
	group.Wait()
	user := account(t, "a")
	if claims.Load() != 1 || user.BonusStreak != 1 || user.ImageTokens != 10+int(reward.Load()) {
		t.Fatalf("%d claims, user %+v", claims.Load(), user)
	}
}

func TestMissedBonus(t *testing.T) {
	testDB(t)
	for _, action := range []BonusAction{SaveStreak, ResetStreak} {
		user := account(t, "a")
		user.ImageTokens = 35
		user.BonusStreak = 9
		user.LastBonus = time.Now().Add(-49 * time.Hour).Format(time.RFC3339)
		if !UpdateUser(user) {
			t.Fatal("failed to set missed streak")
		}
		missed, err := GetUserReward("a", ClaimBonus)
		if err != nil || missed.Status != status.MISSED || missed.User != user {
			t.Fatalf("missed claim: %+v, %v", missed, err)
		}
		result, err := GetUserReward("a", action)
		if err != nil || result.User.ImageTokens != 35-result.Cost+result.Reward {
			t.Fatalf("resolution: %+v, %v", result, err)
		}
		if action == SaveStreak && (result.Cost != 3 || result.User.BonusStreak != 10 || result.Reward%2 != 0) {
			t.Fatalf("save streak: %+v", result)
		}
		if action == ResetStreak && (result.Cost != 0 || result.User.BonusStreak != 1) {
			t.Fatalf("reset streak: %+v", result)
		}
		if _, err := GetUserReward("a", action); !errors.Is(err, ErrStreakUnavailable) || account(t, "a") != result.User {
			t.Fatalf("repeated button click: %v", err)
		}
	}
}

func TestThreadHistoryWithOneFreeConnection(t *testing.T) {
	testDB(t)
	for _, text := range []string{"first", "second", "third"} {
		err := SaveConversationMessage(ConversationMessage{ThreadId: "t", MessageId: text, CommandName: "bot", Role: "user", Content: text})
		if err != nil {
			t.Fatal(err)
		}
	}
	for range 11 {
		conn, err := GetConn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer PutConn(conn)
	}
	thread, err := GetConversationThreadByMessageID("third", 2)
	if err != nil || thread == nil || len(thread.Messages) != 2 || thread.Messages[0].Content != "second" || thread.Messages[1].Content != "third" {
		t.Fatalf("history: %+v, %v", thread, err)
	}
}

func TestImageCharge(t *testing.T) {
	testDB(t)
	failed := errors.New("delivery failed")
	err := WithTokenCharge(1, "a", func() error {
		if _, err := TransferBotPersonTokens(9, "a", "b"); err != nil {
			t.Fatal(err)
		}
		if _, err := SpendTokens(1, "a"); !errors.Is(err, ErrInsufficientTokens) {
			t.Fatalf("charge not reserved: %v", err)
		}
		return failed
	})
	if !errors.Is(err, failed) || account(t, "a").ImageTokens != 1 {
		t.Fatalf("refund failed: %v", err)
	}
	if err := WithTokenCharge(1, "a", func() error { return nil }); err != nil || account(t, "a").ImageTokens != 0 {
		t.Fatalf("charge failed: %v", err)
	}
	if err := WithTokenCharge(1, "a", func() error {
		t.Fatal("started request with insufficient balance")
		return nil
	}); !errors.Is(err, ErrInsufficientTokens) {
		t.Fatalf("unexpected error: %v", err)
	}
}

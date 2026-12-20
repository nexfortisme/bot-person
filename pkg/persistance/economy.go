package persistance

import (
	"errors"
	"math/rand"
	"time"

	status "main/pkg/persistance/eums"
	"main/pkg/util"

	"zombiezen.com/go/sqlite"
)

var ErrInsufficientTokens = errors.New("insufficient tokens")

func AddBotPersonTokens(amount int, userID string) bool {
	if amount <= 0 {
		return false
	}
	return withUserTransaction(func(db *sqlite.Conn) error {
		return creditTokens(db, amount, userID)
	}) == nil
}

func creditTokens(db *sqlite.Conn, amount int, userID string) error {
	user, err := getUser(db, userID)
	if err != nil {
		return err
	}
	user.ImageTokens += amount
	return saveBalance(db, user)
}

func SpendTokens(amount int, userID string) (int, error) {
	return debitTokens(amount, userID, "")
}

// WithTokenCharge reserves the cost before starting a paid request. The
// potentially slow network calls run outside the SQLite transaction.
func WithTokenCharge(amount int, userID string, deliver func() error) error {
	if _, err := SpendTokens(amount, userID); err != nil {
		if errors.Is(err, ErrInsufficientTokens) {
			return err
		}
		return errors.New("could not charge tokens, please try again later")
	}
	if err := deliver(); err != nil {
		if !AddBotPersonTokens(amount, userID) {
			return errors.New("delivery failed and tokens could not be refunded, please contact an admin")
		}
		return err
	}
	return nil
}

func TransferBotPersonTokens(amount int, from, to string) (int, error) {
	if to == "" || from == to {
		return 0, errors.New("invalid recipient")
	}
	return debitTokens(amount, from, to)
}

// Return the sender's balance from the same transaction as the debit.
func debitTokens(amount int, from, to string) (int, error) {
	if amount <= 0 {
		return 0, errors.New("amount must be positive")
	}
	var balance int
	err := withUserTransaction(func(db *sqlite.Conn) error {
		user, err := getUser(db, from)
		if err != nil {
			return err
		}
		if user.ImageTokens < amount {
			return ErrInsufficientTokens
		}
		user.ImageTokens -= amount
		balance = user.ImageTokens
		if err := saveBalance(db, user); err != nil {
			return err
		}
		if to != "" {
			return creditTokens(db, amount, to)
		}
		return nil
	})
	return balance, err
}

type BonusAction int

const (
	ClaimBonus BonusAction = iota
	SaveStreak
	ResetStreak
)

type BonusResult struct {
	User         User
	Status       status.RewardStatus
	Reward, Cost int
	NextBonus    time.Time
}

var ErrStreakUnavailable = errors.New("streak no longer needs saving")

func GetUserReward(userID string, action BonusAction) (BonusResult, error) {
	var result BonusResult
	err := withUserTransaction(func(db *sqlite.Conn) error {
		user, err := getUser(db, userID)
		if err != nil {
			return err
		}
		result.User = *user
		now := time.Now()
		if user.LastBonus != "" {
			last, err := time.Parse(time.RFC3339, user.LastBonus)
			if err != nil {
				return err
			}
			result.NextBonus = last.Add(24 * time.Hour)
			if now.Before(result.NextBonus) {
				result.Status = status.TOO_EARLY
			} else if now.After(last.Add(48 * time.Hour)) {
				result.Status = status.MISSED
			} else {
				result.Status = status.AVAILABLE
			}
		} else {
			result.Status = status.AVAILABLE
		}

		// Recheck eligibility under the write lock, including repeated button clicks.
		if action == ClaimBonus {
			if result.Status != status.AVAILABLE {
				return nil
			}
		} else if result.Status != status.MISSED {
			return ErrStreakUnavailable
		} else if action == SaveStreak {
			result.Cost = user.ImageTokens / 10
		} else if action == ResetStreak {
			user.BonusStreak = 0
		} else {
			return errors.New("invalid bonus action")
		}

		user.BonusStreak++
		_, modifier := util.GetStreakStringAndModifier(user.BonusStreak)
		result.Reward = util.GetUserBonus(1, 4, modifier)
		user.ImageTokens += result.Reward - result.Cost
		user.LastBonus = now.Format(time.RFC3339Nano)
		result.User = *user
		result.Status = status.AVAILABLE
		return saveBalance(db, user)
	})
	return result, err
}

func BuyLootbox(userId string) (int, int, error) {

	user, err := GetUser(userId)

	if err != nil {
		return -1, -1, err
	}

	if user.ImageTokens < 5 {
		return -1, -1, errors.New("you do not have the 5 tokens needed to purchase a lootbox")
	} else {
		user.ImageTokens -= 5
	}

	random := rand.New(rand.NewSource(time.Now().UnixMilli()))
	lootboxSeed := random.Intn(9999999999) + 1000000000

	val := hashLootBoxSeed(lootboxSeed)
	reward := 0

	if val <= 7992 {
		reward += 3
	} else if val > 7992 && val <= 9590 {
		reward += 8
	} else if val > 9590 && val <= 9910 {
		reward += 15
	} else if val > 9910 && val <= 9974 {
		reward += 25
	} else if val > 9974 && val <= 10000 {
		reward += 50
	}

	user.ImageTokens += reward

	if !UpdateUser(*user) {
		return -1, -1, errors.New("error updating user record")
	} else {
		return reward, lootboxSeed, nil
	}

}

func hashLootBoxSeed(bar int) int {

	/*
	* Blue – 100 items – 79.92%
	* Purple – 20 items – 15.98%
	* Pink – 4 items – 3.2%
	* Red – 0.8 items – 0.64%
	* Yellow – 0.32 items – 0.26%
	 */

	modifier := 1000000000

	total := 1

	for i := 1; i < 11; i++ {
		num := (bar / modifier) % 10
		modifier /= 10

		if i <= 8 {
			if num != 0 {
				total *= num
			} else {
				total += 10
			}
		} else {
			if num != 0 {
				total *= num
			} else {
				total += 10
			}
		}

	}

	return total % 10000
}

// func APictureIsWorthAThousand(incomingMessage string, m *discordgo.MessageCreate) {

// 	// Looking at messages in the channel and returning WORD_COUNT / 1000 number of tokens
// 	// ie. A picture is worth 1000 words
// 	wordCount := len(strings.Fields(incomingMessage))
// 	tokenValue := fmt.Sprintf("%.2f", (float64(wordCount) / 1000.0))
// 	tokenAddAmount, _ := strconv.ParseInt(tokenValue, 10, 64)

// 	AddBotPersonTokens(tokenAddAmount, m.Author.ID)
// }

package persistance

import "time"

type BPInteraction int

const (
	BPChatInteraction       BPInteraction = iota // anything with the divinci chat model
	BPImageRequest                               // any image request
	BPBadBotInteraction                          // bad bot
	BPGoodBotInteraction                         // good bot
	BPBasicInteraction                           // any basic bot interaction
	BPSystemInteraction                          // TODO - Figure out what this means
	BPCreateUserInteraction                      // used by system for creating users
	BPLennyFaceInteracton
)

// The Events table is historical. New chats are stored in ConversationMessages
// without a Discord user ID, so they can only be counted at the bot level.
type BotStats struct {
	Accounts            int
	ChatReplies         int
	ImageEdits          int
	LoggedEvents        int
	LoggedImageRequests int
}

func GetBotStats() (BotStats, error) {
	var stats BotStats
	err := RunQuery(`SELECT
		(SELECT COUNT(DISTINCT UserId) FROM Users WHERE UserId NOT IN ('', 'SYSTEM')),
		COUNT(*) FILTER (WHERE CommandName != 'image'),
		COUNT(*) FILTER (WHERE CommandName = 'image'),
		(SELECT COUNT(*) FROM Events),
		(SELECT COUNT(*) FROM Events WHERE EventType = '16')
		FROM ConversationMessages WHERE Role = 'assistant'`, &stats)
	return stats, err
}

func GetUserStats(userId string) (MyStats, error) {
	user, err := GetUser(userId)
	if err != nil {
		return MyStats{}, err
	}

	// Keep the event IDs used by existing databases, including chat in the total.
	var counts struct {
		Total, Good, Bad, Loot, Images, Chats int
	}
	err = RunQuery(`SELECT COUNT(*),
		COUNT(*) FILTER (WHERE EventType = '34'),
		COUNT(*) FILTER (WHERE EventType = '33'),
		COUNT(*) FILTER (WHERE EventType = '9'),
		COUNT(*) FILTER (WHERE EventType = '16'),
		COUNT(*) FILTER (WHERE EventType IN ('12', '13'))
		FROM Events WHERE EventUser = ?`, &counts, userId)
	if err != nil {
		return MyStats{}, err
	}

	stats := MyStats{
		InteractionCount: counts.Total,
		GoodBotCount:     counts.Good,
		BadBotCount:      counts.Bad,
		LootBoxCount:     counts.Loot,
		ImageCount:       counts.Images,
		ChatCount:        counts.Chats,
		ImageTokens:      user.ImageTokens,
		BonusStreak:      user.BonusStreak,
	}
	if user.LastBonus != "" {
		stats.LastBonus, err = time.Parse(time.RFC3339, user.LastBonus)
	}
	return stats, err
}

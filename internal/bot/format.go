package bot

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"blackjack-bot/internal/blackjack"
	"blackjack-bot/internal/cards"
)

func waitingText(game *blackjack.Game, deadline time.Time) string {
	names := make([]string, 0, len(game.Players))
	for _, p := range game.Players {
		names = append(names, p.Display)
	}
	return fmt.Sprintf("21点等待中\n下注：%d\n人数：%d/7\n玩家：%s\n自动开局：%s",
		game.Bet, len(game.Players), strings.Join(names, "、"), deadline.Format("15:04:05"))
}

func waitingKeyboard(gameID string) tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("加入", "join:"+gameID),
			tgbotapi.NewInlineKeyboardButtonData("开局", "begin:"+gameID),
		),
	)
}

func handLine(p blackjack.Player, handIdx int) string {
	hand := p.Hands[handIdx]
	name := p.Display
	if len(p.Hands) > 1 {
		name = fmt.Sprintf("%s 手牌%d", p.Display, handIdx+1)
	}
	extra := ""
	if hand.Doubled {
		extra = "，已加倍"
	}
	return fmt.Sprintf("%s：%s（%d点，%s%s）", name, cards.CardsString(hand.Cards), blackjack.HandValue(hand.Cards), playerStatus(hand.Status), extra)
}

func gameText(game *blackjack.Game, deadline time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "庄家明牌：%s\n", boardText(game.DealerVisibleCards()))
	current := game.CurrentPlayer()
	for _, p := range game.Players {
		for h := range p.Hands {
			marker := " "
			if current != nil && current.UserID == p.UserID && h == game.CurrentHand {
				marker = ">"
			}
			fmt.Fprintf(&b, "%s %s\n", marker, handLine(p, h))
		}
	}
	if current != nil {
		fmt.Fprintf(&b, "轮到：%s，截止 %s", current.Display, deadline.Format("15:04:05"))
	}
	return b.String()
}

func settlementText(game *blackjack.Game) string {
	var b strings.Builder
	fmt.Fprintf(&b, "21点结束\n庄家：%s（%d点）\n玩家手牌：\n", cards.CardsString(game.Dealer), blackjack.HandValue(game.Dealer))
	for _, p := range game.Players {
		for h := range p.Hands {
			fmt.Fprintf(&b, "%s\n", handLine(p, h))
		}
	}
	for _, award := range game.Awards {
		name := playerName(game, award.UserID)
		fmt.Fprintf(&b, "%s：下注 %d，返还 %d，净输赢 %+d（%s）\n", name, award.Bet, award.Payout, award.Net, award.Reason)
	}
	return strings.TrimSpace(b.String())
}

func actionKeyboard(game *blackjack.Game) tgbotapi.InlineKeyboardMarkup {
	buttons := [][]tgbotapi.InlineKeyboardButton{
		{
			tgbotapi.NewInlineKeyboardButtonData("看牌", "hand:"+game.ID),
		},
	}
	if game.CurrentPlayer() != nil {
		row := []tgbotapi.InlineKeyboardButton{
			tgbotapi.NewInlineKeyboardButtonData("要牌", "act:"+game.ID+":hit"),
			tgbotapi.NewInlineKeyboardButtonData("停牌", "act:"+game.ID+":stand"),
		}
		if game.CanDoubleCurrent() {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData("加倍", "act:"+game.ID+":double"))
		}
		if game.CanSplitCurrent() {
			row = append(row, tgbotapi.NewInlineKeyboardButtonData("分牌", "act:"+game.ID+":split"))
		}
		buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(row...))
	}
	return tgbotapi.NewInlineKeyboardMarkup(buttons...)
}

func displayName(user *tgbotapi.User) string {
	if user == nil {
		return "未知玩家"
	}
	if user.UserName != "" {
		return "@" + user.UserName
	}
	name := strings.TrimSpace(user.FirstName + " " + user.LastName)
	if name == "" {
		return strconv.FormatInt(user.ID, 10)
	}
	return name
}

func boardText(c []cards.Card) string {
	if len(c) == 0 {
		return "尚无"
	}
	return cards.CardsString(c)
}

func playerName(game *blackjack.Game, userID int64) string {
	for _, p := range game.Players {
		if p.UserID == userID {
			return p.Display
		}
	}
	return strconv.FormatInt(userID, 10)
}

func playerHandText(game *blackjack.Game, userID int64) (string, bool) {
	for _, p := range game.Players {
		if p.UserID == userID {
			if len(p.Hands) == 0 || len(p.Hands[0].Cards) == 0 {
				return "", false
			}
			parts := make([]string, 0, len(p.Hands))
			for _, hand := range p.Hands {
				parts = append(parts, fmt.Sprintf("%s（%d点）", cards.CardsString(hand.Cards), blackjack.HandValue(hand.Cards)))
			}
			return strings.Join(parts, "；"), true
		}
	}
	return "", false
}

func actionLabel(kind blackjack.ActionKind) string {
	switch kind {
	case blackjack.ActionHit:
		return "要牌"
	case blackjack.ActionStand:
		return "停牌"
	case blackjack.ActionDouble:
		return "加倍"
	case blackjack.ActionSplit:
		return "分牌"
	default:
		return string(kind)
	}
}

func playerStatus(status string) string {
	switch status {
	case blackjack.PlayerWaiting:
		return "等待"
	case blackjack.PlayerActive:
		return "行动中"
	case blackjack.PlayerStand:
		return "停牌"
	case blackjack.PlayerBust:
		return "爆牌"
	case blackjack.PlayerBlackjack:
		return "Blackjack"
	default:
		return status
	}
}

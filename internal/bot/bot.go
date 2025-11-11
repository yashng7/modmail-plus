package bot

import (
	// "fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/yashng7/modmail-plus/internal/db"
	"github.com/yashng7/modmail-plus/internal/logger"
	"github.com/yashng7/modmail-plus/internal/models"
	"go.uber.org/zap"
)

const MOD_SERVER_ID = "1437672152869634234" // Modmail Server ID

func MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.Bot {
		return
	}

	// Handle DMs → create or find ticket
	if m.GuildID == "" {
		handleDM(s, m)
		return
	}

	// Handle mod replies in ticket channel → relay to user
	handleModReply(s, m)
}

func handleDM(s *discordgo.Session, m *discordgo.MessageCreate) {
	var ticket models.Ticket
	result := db.DB.Where("user_id = ? AND status = ?", m.Author.ID, "open").First(&ticket)

	if result.Error == nil {
		// Existing open ticket — send message to mod channel
		s.ChannelMessageSend(ticket.ChannelID, "<@"+m.Author.ID+"> says: "+m.Content)
		return
	}

	// Create new ticket
	channel, err := s.GuildChannelCreate(MOD_SERVER_ID, m.Author.Username+"-ticket", discordgo.ChannelTypeGuildText)
	if err != nil {
		logger.Error("Failed to create ticket channel", zap.Error(err))
		s.ChannelMessageSend(m.ChannelID, "⚠️ Failed to create ticket. Try again or contact admin.")
		return
	}

	ticket = models.Ticket{
		UserID:    m.Author.ID,
		ChannelID: channel.ID,
		Status:    "open",
		CreatedAt: time.Now().Unix(),
	}

	if err := db.DB.Create(&ticket).Error; err != nil {
		logger.Error("Failed to save ticket", zap.Error(err))
		s.ChannelMessageSend(m.ChannelID, "⚠️ Ticket created but failed to save. Contact admin.")
		return
	}

	s.ChannelMessageSend(channel.ID, "📩 New ticket from <@"+m.Author.ID+">\n> "+m.Content)
	s.ChannelMessageSend(m.ChannelID, "📬 Your ticket is open! A mod will reply soon.\nUse `/close` when done.")
}

func handleModReply(s *discordgo.Session, m *discordgo.MessageCreate) {
	var ticket models.Ticket
	result := db.DB.Where("channel_id = ? AND status = ?", m.ChannelID, "open").First(&ticket)
	if result.Error != nil {
		return // not a ticket channel
	}

	// Relay mod message to user DM
	_, err := s.UserChannelCreate(ticket.UserID)
	if err != nil {
		s.ChannelMessageSend(m.ChannelID, "⚠️ Failed to DM user. Maybe they blocked bots?")
		return
	}

	s.ChannelMessageSend(ticket.UserID, "**Mod says:** "+m.Content)
}

func InteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.ApplicationCommandData().Name == "close" {
		closeTicket(s, i)
	}
}

func closeTicket(s *discordgo.Session, i *discordgo.InteractionCreate) {
	channelID := i.ChannelID

	var ticket models.Ticket
	result := db.DB.Where("channel_id = ? AND status = ?", channelID, "open").First(&ticket)
	if result.Error != nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No open ticket found in this channel.",
			},
		})
		return
	}

	ticket.Status = "closed"
	ticket.ClosedAt = time.Now().Unix()
	db.DB.Save(&ticket)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "✅ Ticket closed. Channel will be deleted in 5 seconds.",
		},
	})

	// Delete channel after delay
	time.AfterFunc(5*time.Second, func() {
		s.ChannelDelete(channelID)
	})

	// Notify user
	ch, err := s.UserChannelCreate(ticket.UserID)
	if err == nil {
		s.ChannelMessageSend(ch.ID, "✅ Your ticket has been closed by a mod. Thank you!")
	}
}
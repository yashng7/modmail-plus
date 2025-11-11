// cmd/bot/main.go
package main

import (
	// "fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/yashng7/modmail-plus/internal/bot"
	"github.com/yashng7/modmail-plus/internal/config"
	"github.com/yashng7/modmail-plus/internal/db"
	"github.com/yashng7/modmail-plus/internal/logger"
	"github.com/yashng7/modmail-plus/internal/models"
	"go.uber.org/zap"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg, err := config.LoadConfig(".")
	if err != nil {
		logger.Error("Failed to load config", zap.Error(err))
		os.Exit(1)
	}

	db.Init(cfg)
	err = db.DB.AutoMigrate(&models.Ticket{})
	if err != nil {
		logger.Error("Failed to migrate database", zap.Error(err))
		os.Exit(1)
	}

	dg, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		logger.Error("Error creating Discord session", zap.Error(err))
		os.Exit(1)
	}

	// Register handlers
	dg.AddHandler(bot.MessageCreate)
	dg.AddHandler(bot.InteractionCreate)

	// Register slash command
	_, err = dg.ApplicationCommandCreate(dg.State.User.ID, "", &discordgo.ApplicationCommand{
		Name:        "close",
		Description: "Close the current ticket",
	})
	if err != nil {
		logger.Error("Failed to register /close command", zap.Error(err))
	}

	err = dg.Open()
	if err != nil {
		logger.Error("Error opening Discord connection", zap.Error(err))
		os.Exit(1)
	}

	logger.Info("Bot is now running. Press CTRL-C to exit.")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
	<-sc

	logger.Info("Shutting down bot...")
	dg.Close()
}
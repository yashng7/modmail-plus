# ModMail — Discord ModMail Bot in Go

A lightweight bot that lets users DM it to open private mod tickets. Messages sync both ways. Close with `/close`.

Built with: Go • DiscordGo • PostgreSQL • Docker

---

## 🚀 Setup

1. **Clone repo**
   ```bash
   git clone https://github.com/yashng7/modmail-plus.git
   cd modmail-plus
   ```

2. **Set up `.env`**
   ```bash
   cp .env.example .env
   ```
   Edit `.env`:
   - `DISCORD_TOKEN=` your bot token from Discord Dev Portal
   - Keep `DB_HOST=db` if using Docker

3. **Set Server ID**
   In `internal/bot/bot.go`, replace:
   ```go
   const MOD_SERVER_ID = "YOUR_SERVER_ID_HERE"
   ```
   → Paste your Discord server ID (right-click server > Copy ID).

4. **Run with Docker**
   ```bash
   docker-compose up --build
   ```

✅ Bot starts → DM it on Discord to test!

---

## 🐳 Requirements

- Docker Desktop (or Docker + Compose)
- Go 1.22+ (only needed if building manually)

---

## 💡 Commands

- User DMs bot → creates ticket channel in your mod server
- Mods reply in channel → user gets DM
- Type `/close` in ticket channel → closes & deletes it

---

## 📁 Structure

```
cmd/          # Main bot entry
internal/     # Core logic (bot, db, models)
docker-compose.yml
Dockerfile
.env.example
```

---

## 🛑 Note

- Invite bot with proper permissions:  
  `https://discord.com/oauth2/authorize?client_id=YOUR_CLIENT_ID&permissions=8&scope=bot+applications.commands`

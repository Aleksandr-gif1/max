package main

import (
	"context"
	"fmt"
	"log"
	"max_bot/callbacks"
	"max_bot/db"
	"max_bot/keyboards"
	"os"

	"github.com/joho/godotenv"
	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

func main() {
	godotenv.Load()
	Api, _ := maxbot.New(os.Getenv("TOKEN"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := db.InitDB(); err != nil {
		log.Fatal("❌ Ошибка инициализации БД:", err)
	}
	defer db.DB.Close()
	kb := keyboards.BuildKeyboards(Api)

	// keyboard_menu ------------------------------------------------------------------------------------->
	keyboard_menu := kb.Menu

	info, err := Api.Bots.GetBot(ctx)
	fmt.Printf("Get me: %#v %#v", info, err)

	for upd := range Api.GetUpdates(ctx) {

		switch upd := upd.(type) {
		case *schemes.MessageCallbackUpdate:
			callbacks.Callback(upd, Api, ctx, kb)

		case *schemes.MessageCreatedUpdate:
			if upd.GetCommand() == "/start" {
				Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.GetChatID()).
					AddKeyboard(keyboard_menu).
					SetText(fmt.Sprintf("👋 Привет, это %s!\n\n🛡️ Это бот-помощник по кибербезопасности!\n\nС ним ты:\n• Научишься распознавать мошенников 🕵️‍♂️\n• Узнаешь, как защитить свои данные 🔒\n• Станешь увереннее в цифровом мире 💪\n\nВыбери, с чего начнём:\n🔹 Теория — основы безопасности\n🔹 Практика — реальные кейсы и тесты", info.Name)))
			}
		}
	}

}

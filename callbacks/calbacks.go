package callbacks

import (
	"context"
	"fmt"
	"log"
	"max_bot/db"
	"max_bot/keyboards"

	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

var (
	ans_test int
)

func Callback(
	upd *schemes.MessageCallbackUpdate,
	Api *maxbot.Api, ctx context.Context,
	keyboard *keyboards.Keyboards) {
	if upd.Callback.Payload == "lessons" {
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Lessons).
			SetText("       Уроки       "))
	}
	if upd.Callback.Payload == "tests" {
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test).
			SetText("	ТЕСТЫ	"))
	}

	//lessons_Callbacks --------------------------------------------------------------------------------------------------------------------------------->
	//1

	if upd.Callback.Payload == "first_lesson" {
		article, err := db.GetArticleByID(1)
		if err != nil {
			log.Fatal("Ошибка получения статьи:", err)
		}
		if article == nil {
			log.Println("Статья не найдена")
		} else {
			log.Printf("✅ Найдена статья: %d — %s", article.ID, article.Title)
		}

		if err != nil {
			log.Printf("⚠️ Ошибка загрузки статьи: %v", err)
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Callback.GetChatID()).SetText("Ошибка!"))
		}
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText(fmt.Sprintf("%s \n\n %s", article.Title, article.Content)))

		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test1).
			SetText("🧪 Тест: «Умеете ли вы распознавать телефонных мошенников?»"))
	}
	//2
	if upd.Callback.Payload == "second_lesson" {
		article, err := db.GetArticleByID(2)
		if err != nil {
			log.Fatal("Ошибка получения статьи:", err)
		}
		if article == nil {
			log.Println("Статья не найдена")
		} else {
			log.Printf("✅ Найдена статья: %d — %s", article.ID, article.Title)
		}
		if err != nil {
			log.Printf("⚠️ Ошибка загрузки статьи: %v", err)
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText("Ошибка!"))
		}
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText(fmt.Sprintf("%s \n\n %s", article.Title, article.Content)))

		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test2).
			SetText("🧪 Тест: «Чёрные кредиторы — проверь свою бдительность»"))
	}

	// SetText("🧪 Тест: «Чёрные кредиторы — проверь свою бдительность»"))

	if upd.Callback.Payload == "third_lesson" {
		article, err := db.GetArticleByID(3)
		if err != nil {
			log.Fatal("Ошибка получения статьи:", err)
		}
		if article == nil {
			log.Println("Статья не найдена")
		} else {
			log.Printf("✅ Найдена статья: %d — %s", article.ID, article.Title)
		}
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText(fmt.Sprintf("%s \n\n %s", article.Title, article.Content)))

		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test3).
			SetText("🧪 Тест: «Чёрные кредиторы — проверь свою бдительность»"))
	}
	//4
	if upd.Callback.Payload == "fourth_lesson" {
		article, err := db.GetArticleByID(4)
		if err != nil {
			log.Fatal("Ошибка получения статьи:", err)
		}
		if article == nil {
			log.Println("Статья не найдена")
		} else {
			log.Printf("✅ Найдена статья: %d — %s", article.ID, article.Title)
		}
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText(fmt.Sprintf("%s \n\n %s", article.Title, article.Content)))

		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test4).
			SetText("🧪 Тест: «Чёрные кредиторы — проверь свою бдительность»"))
	}
	//5
	if upd.Callback.Payload == "fifth_lesson" {
		article, err := db.GetArticleByID(5)
		if err != nil {
			log.Fatal("Ошибка получения статьи:", err)
		}
		if article == nil {
			log.Println("Статья не найдена")
		} else {
			log.Printf("✅ Найдена статья: %d — %s", article.ID, article.Title)
		}

		if err != nil {
			log.Printf("⚠️ Ошибка загрузки статьи: %v", err)
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText("Ошибка!"))
		}
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).SetText(fmt.Sprintf("%s \n\n %s", article.Title, article.Content)))

		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Test5).
			SetText("🧪 Тест: «Фишинг от налоговой — проверь свою бдительность»"))
	}
	//lessons_Callbacks --------------------------------------------------------------------------------------------------------------------------------->

	//tests_Callbacks ----------------------------------------------------------------------------------------------------------------------------------->
	if upd.Callback.Payload == "first_test" {
		test, err := db.GetTestByID(1)

		if err != nil {
			log.Fatalf("Ошибка получения теста из бд %w", err)
		}
		if test == nil {
			log.Println("Тест не найден")
		}
		ans_test = test.Ans
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Ans).
			SetText(fmt.Sprintf("%s \n \n %s", test.Title, test.Content)))

	}
	if upd.Callback.Payload == "second_test" {
		test, err := db.GetTestByID(2)

		if err != nil {
			log.Fatalf("Ошибка получения теста из бд %w", err)
		}
		if test == nil {
			log.Println("Тест не найден")
		}
		ans_test = test.Ans
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Ans).
			SetText(fmt.Sprintf("%s \n \n %s", test.Title, test.Content)))

	}
	if upd.Callback.Payload == "third_test" {
		test, err := db.GetTestByID(3)

		if err != nil {
			log.Fatalf("Ошибка получения теста из бд %w", err)
		}
		if test == nil {
			log.Println("Тест не найден")
		}
		ans_test = test.Ans
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Ans).
			SetText(fmt.Sprintf("%s \n \n %s", test.Title, test.Content)))

	}

	if upd.Callback.Payload == "fourth_test" {
		test, err := db.GetTestByID(4)

		if err != nil {
			log.Fatalf("Ошибка получения теста из бд %w", err)
		}
		if test == nil {
			log.Println("Тест не найден")
		}
		ans_test = test.Ans
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Ans).
			SetText(fmt.Sprintf("%s \n \n %s", test.Title, test.Content)))

	}
	if upd.Callback.Payload == "fifth_test" {
		test, err := db.GetTestByID(5)

		if err != nil {
			log.Fatalf("Ошибка получения теста из бд %w", err)
		}
		if test == nil {
			log.Println("Тест не найден")
		}
		ans_test = test.Ans
		Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
			AddKeyboard(keyboard.Ans).
			SetText(fmt.Sprintf("%s \n \n %s", test.Title, test.Content)))

	}
	//tests_Callbacks ----------------------------------------------------------------------------------------------------------------------------------->

	//ans_Callbacks ------------------------------------------------------------------------------------------------------------------------------------->
	if upd.Callback.Payload == "first" {
		if ans_test == 1 {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("ПРАВИЛЬНО!"))

		} else {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("НЕ ПРАВИЛЬНО!"))

		}
	}
	if upd.Callback.Payload == "second" {
		if ans_test == 2 {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("ПРАВИЛЬНО!"))

		} else {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("НЕ ПРАВИЛЬНО!"))

		}
	}
	if upd.Callback.Payload == "third" {
		if ans_test == 3 {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("ПРАВИЛЬНО!"))

		} else {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("НЕ ПРАВИЛЬНО!"))

		}
	}
	if upd.Callback.Payload == "fourth" {
		if ans_test == 4 {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("ПРАВИЛЬНО!"))

		} else {
			Api.Messages.Send(ctx, maxbot.NewMessage().SetChat(upd.Message.Recipient.ChatId).
				SetText("НЕ ПРАВИЛЬНО!"))

		}
	}
	//ans_Callbacks ------------------------------------------------------------------------------------------------------------------------------------->
}

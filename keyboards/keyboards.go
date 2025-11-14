package keyboards

import (
	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type Keyboards struct {
	Menu    *maxbot.Keyboard
	Lessons *maxbot.Keyboard
	Test    *maxbot.Keyboard
	Test1   *maxbot.Keyboard
	Test2   *maxbot.Keyboard
	Test3   *maxbot.Keyboard
	Test4   *maxbot.Keyboard
	Test5   *maxbot.Keyboard
	Ans     *maxbot.Keyboard
}

func BuildKeyboards(Api *maxbot.Api) *Keyboards {
	menu := Api.Messages.NewKeyboardBuilder()
	menu.AddRow().AddCallback("УРОКИ", schemes.DEFAULT, "lessons")
	menu.AddRow().AddCallback("ПРОЙТИ ТЕСТИРОВАНИЕ", schemes.DEFAULT, "tests")

	lessons := Api.Messages.NewKeyboardBuilder()
	lessons.AddRow().AddCallback("Как атакуют телефонные мошенники", schemes.DEFAULT, "first_lesson")
	lessons.AddRow().AddCallback("О мошеннических кредитах", schemes.DEFAULT, "second_lesson")
	lessons.AddRow().AddCallback("О чёрных кредиторах", schemes.DEFAULT, "third_lesson")
	lessons.AddRow().AddCallback("О мошенничестве в социальных сетях", schemes.DEFAULT, "fourth_lesson")
	lessons.AddRow().AddCallback("О фишинговых письмах об уплате налогов", schemes.DEFAULT, "fifth_lesson")

	// Общая клавиатура для всех тестов (можно использовать одну)
	test := Api.Messages.NewKeyboardBuilder()
	test.AddRow().AddCallback("1 Начать!", schemes.DEFAULT, "first_test")
	test.AddRow().AddCallback("2 Начать!", schemes.DEFAULT, "second_test")
	test.AddRow().AddCallback("3 Начать!", schemes.DEFAULT, "third_test")
	test.AddRow().AddCallback("4 Начать!", schemes.DEFAULT, "fourth_test")
	test.AddRow().AddCallback("5 Начать!", schemes.DEFAULT, "fifth_test")

	// Отдельные клавиатуры (если нужна специфика)
	test1 := Api.Messages.NewKeyboardBuilder()
	test1.AddRow().AddCallback("1 Начать!", schemes.DEFAULT, "first_test")
	test2 := Api.Messages.NewKeyboardBuilder()
	test2.AddRow().AddCallback("2 Начать!", schemes.DEFAULT, "second_test")
	test3 := Api.Messages.NewKeyboardBuilder()
	test3.AddRow().AddCallback("3 Начать!", schemes.DEFAULT, "third_test")
	test4 := Api.Messages.NewKeyboardBuilder()
	test4.AddRow().AddCallback("4 Начать!", schemes.DEFAULT, "fourth_test")
	test5 := Api.Messages.NewKeyboardBuilder()
	test5.AddRow().AddCallback("5 Начать!", schemes.DEFAULT, "fifth_test")

	ans := Api.Messages.NewKeyboardBuilder()
	ans.AddRow().
		AddCallback("1", schemes.DEFAULT, "first").
		AddCallback("2", schemes.DEFAULT, "second")
	ans.AddRow().
		AddCallback("3", schemes.DEFAULT, "third").
		AddCallback("4", schemes.DEFAULT, "fourth")

	return &Keyboards{
		Menu:    menu,
		Lessons: lessons,
		Test:    test,
		Test1:   test1,
		Test2:   test2,
		Test3:   test3,
		Test4:   test4,
		Test5:   test5,
		Ans:     ans,
	}
}

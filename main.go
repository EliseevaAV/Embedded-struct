package main

import (
	"fmt"
)

// Human - структура для описания человека
type Human struct {
	Name string
	Age  int
}

// Метод Human выводит приветствие
func (h Human) Greet() {
	fmt.Printf("Привет, я %s, %d года.\n", h.Name, h.Age)
}

// Метод Human увеличивает возраст на 1 год
func (h *Human) CelebrateBirthday() {
	h.Age = h.Age + 1
	fmt.Printf("С днем рождения, %s! Тебе %d.\n", h.Name, h.Age)

}

// Action - структура, которая встраивает Human, благодаря этому Action "наследует" все его методы
type Action struct {
	Human // embedded struct
	Role  string
}

// Метод Action: описание человека и его роли
func (a Action) Describe() {
	fmt.Printf("%s - %s (возраст %d).\n", a.Name, a.Role, a.Age)
}

func main() {
	// Создаем обьект Action с полями Human и Role
	a := Action{
		Human: Human{
			Name: "Саша",
			Age:  34,
		},
		Role: "Инструктор йоги",
	}
	// Вызываем методы Human через  Action
	a.Greet()
	a.CelebrateBirthday()

	// Работаем с указателем pointer receiver
	aPtr := &a
	aPtr.CelebrateBirthday()

	// Вызываем метод Action
	a.Describe()
}

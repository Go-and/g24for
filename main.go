package main

import "fmt"

func main() {
    // Пример 1: Классический цикл for (с условием)
    fmt.Println("Пример 1: Классический for")
    for i := 0; i < 3; i++ {
        fmt.Printf("Итерация %d\n", i)
    }

    // Пример 2: For как while (только условие)
    fmt.Println("\nПример 2: For как while")
    count := 1
    for count <= 3 {
        fmt.Printf("Счётчик: %d\n", count)
        count++
    }

    // Пример 3: Бесконечный цикл с break
    fmt.Println("\nПример 3: Бесконечный цикл")
    n := 0
    for {
        n++
        if n > 2 {
            break // Выход из цикла
        }
        fmt.Printf("Текущее значение n: %d\n", n)
    }

    // Пример 4: Range для итерации по коллекциям
    fmt.Println("\nПример 4: Range для слайса")
    fruits := []string{"яблоко", "банан", "апельсин"}
    for index, value := range fruits {
        fmt.Printf("Индекс: %d, Фрукт: %s\n", index, value)
    }

    // Пример 5: Пропуск индекса или значения
    fmt.Println("\nПример 5: Только значения")
    for _, fruit := range fruits {
        fmt.Printf("Фрукт: %s\n", fruit)
    }

    // Пример 6: Итерация по строке
    fmt.Println("\nПример 6: Итерация по строке")
    for pos, char := range "го" {
        fmt.Printf("Позиция: %d, Символ: %c\n", pos, char)
    }
}
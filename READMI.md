📖 Описание проекта

A Library for Others — это библиотека на Go для чтения и разбора CSV-файлов.
Основная цель проекта — реализовать интерфейс CSVParser, который обеспечивает:
безопасное чтение строк из файла построчно;
корректный парсинг CSV-полей (включая кавычки и запятые внутри полей);
управление ошибками при чтении и обработке данных.
Проект направлен на развитие навыков:
работы с файлами в Go;
обработки данных в формате CSV;
проектирования интерфейсов;
обработки ошибок и управления ресурсами.

🎯 Цели обучения

📁 Работа с файлами и интерфейсом io.Reader

📊 Парсинг CSV вручную

🔒 Инкапсуляция данных (information hiding)

🧱 Проектирование интерфейсов

🚨 Обработка ошибок (ErrQuote, ErrFieldCount)

🧩 Интерфейс

В библиотеке реализуется интерфейс:
type CSVParser interface {
    ReadLine(r io.Reader) (string, error)
    GetField(n int) (string, error)
    GetNumberOfFields() int
}
var (
    ErrQuote      = errors.New("excess or missing \" in quoted-field")
    ErrFieldCount = errors.New("wrong number of fields")
)
⚙️ Описание функций
ReadLine(r io.Reader) (string, error)
Читает одну строку из файла.
Возвращает строку без символов новой строки.
При обнаружении ошибки с кавычками возвращает ErrQuote.
При достижении конца файла возвращает io.EOF.

GetField(n int) (string, error)
Возвращает n-е поле из последней прочитанной строки.
Если n выходит за границы — возвращает ErrFieldCount.

GetNumberOfFields() int
Возвращает количество полей в последней строке.
Поведение не определено, если ReadLine ещё не вызывался.

🧠 Пример использования
package main

import (
    "fmt"
    "io"
    "os"
)

func main() {
    file, err := os.Open("example.csv")
    if err != nil {
        fmt.Println("Error opening file:", err)
        return
    }
    defer file.Close()

    var parser CSVParser = &MyCSVParser{}

    for {
        line, err := parser.ReadLine(file)
        if err != nil {
            if err == io.EOF {
                break
            }
            fmt.Println("Error reading line:", err)
            return
        }

        fmt.Printf("Line: %s | Fields: %d\n", line, parser.GetNumberOfFields())
        for i := 0; i < parser.GetNumberOfFields(); i++ {
            field, _ := parser.GetField(i)
            fmt.Printf("  [%d]: %s\n", i, field)
        }
    }
}

Пример входного файла
Name,Age,Occupation
John Doe,28,Engineer
"Jane, A.",32,Designer
Sam Smith,24,"Developer, Backend"

Line: Name,Age,Occupation | Fields: 3
  [0]: Name
  [1]: Age
  [2]: Occupation
Line: John Doe,28,Engineer | Fields: 3
  [0]: John Doe
  [1]: 28
  [2]: Engineer
Line: "Jane, A.",32,Designer | Fields: 3
  [0]: Jane, A.
  [1]: 32
  [2]: Designer
Line: Sam Smith,24,"Developer, Backend" | Fields: 3
  [0]: Sam Smith
  [1]: 24
  [2]: Developer, Backend

🧼 Требования к проекту

Код должен успешно компилироваться.
Использовать только io.Reader (никаких os.ReadFile, ioutil.ReadAll и т.д.).
Без паник (panic, nil-pointer и т.д.).
Форматирование строго по gofumpt.
Каждая строка читается по мере необходимости, без загрузки всего файла в память.
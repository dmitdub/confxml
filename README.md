# confxml

Инструмент командной строки, который переводит текст на учебном
конфигурационном языке в XML. Входной текст читается из стандартного
ввода, результат пишется в стандартный вывод. Синтаксические и
семантические ошибки сообщаются с указанием строки и столбца.

Разбор текста выполняется с помощью библиотеки
[participle](https://github.com/alecthomas/participle): грамматика языка
описана тегами структур в `src/ast/ast.go`, лексер — правилами в
`src/parser/parser.go`.

## Описание языка

Конфигурация — последовательность объявлений констант:

```
var ИМЯ значение;
```

| Конструкция | Синтаксис |
|---|---|
| Однострочный комментарий | `% текст до конца строки` |
| Многострочный комментарий | `{ текст, возможно на нескольких строках }` |
| Число | `-?(\d+\|\d+\.\d*\|\.\d+)([eE][-+]?\d+)?` |
| Строка | `"Это строка"` |
| Массив | `( значение, значение, ... )`, допускается пустой `()` и вложенность |
| Имя | `[A-Z]+` |
| Объявление константы | `var ИМЯ значение;` |
| Вычисление константы | `#[ИМЯ]` |

Правила:

- значением может быть число, строка, массив или вычисление константы;
- `#[ИМЯ]` заменяется значением константы, объявленной выше по тексту,
  в том числе внутри массивов; результат вычисления — это значение;
- повторное объявление имени и ссылка на необъявленное имя — ошибки;
- числа вне диапазона `float64` (например, `1e999`) — ошибки;
- многострочные комментарии не вкладываются и не могут содержать `}`;
- символы `%` и `{` внутри строк комментариями не считаются.

## Формат вывода

Корневой элемент `<config>`, внутри — по одному элементу
`<constant name="ИМЯ">` для каждого объявления в порядке следования.
Значения записываются элементами `<number>`, `<string>` и `<array>`
(массивы вкладываются). Ссылки `#[ИМЯ]` в выходной документ попадают уже
подставленными. Спецсимволы XML экранируются.

## Настройки и коды возврата

Настроек у инструмента нет: вход — stdin, выход — stdout.

| Код | Значение |
|---|---|
| 0 | успех (также ключ `-h`) |
| 1 | ошибка разбора или вычисления, сообщение в stderr |
| 2 | неверные аргументы командной строки |

## Структура репозитория

```
src/main.go          точка входа
src/cli/             командная строка и связка этапов обработки
src/parser/          лексер и парсер на participle
src/ast/             синтаксическое дерево и грамматика
src/eval/            подстановка констант
src/model/           вычисленные значения
src/xmlout/          вывод в XML
tests/               тесты
examples/            примеры конфигураций и ожидаемый XML
Makefile             сборка, тесты, запуск
```

## Сборка и тесты

Нужен Go 1.24 или новее.

```
go mod tidy        # один раз: скачать зависимости
make build         # бинарный файл bin/confxml
make test          # go test ./tests/...
make run           # запуск на examples/webserver.cfg
```

## Примеры использования

Запуск: `bin/confxml < examples/webserver.cfg > out.xml`
(или `go run ./src < examples/webserver.cfg`).

### Настройки веб-сервера

`examples/webserver.cfg`:

```
% Web server settings
var PORT 8080;
var HOSTS ("alpha.local", "beta.local");
{
  Timeout is given in seconds,
  the value may be fractional
}
var TIMEOUT 2.5;
var BACKENDS (#[HOSTS], "gamma.local");
var LISTEN #[PORT];
```

Результат — в `examples/webserver.xml`; фрагмент:

```xml
<constant name="BACKENDS">
  <array>
    <array>
      <string>alpha.local</string>
      <string>beta.local</string>
    </array>
    <string>gamma.local</string>
  </array>
</constant>
<constant name="LISTEN">
  <number>8080</number>
</constant>
```

### Параметры лабораторного эксперимента

`examples/experiment.cfg`:

```
% Parameters of a laboratory experiment
var TITLE "Pendulum experiment";
var GRAVITY -9.81;
{ Measured lengths in metres }
var LENGTHS (1e-3, .5, 2., -3E+2);
var RUNS (#[LENGTHS], (#[GRAVITY], #[GRAVITY]), ());
```

Результат — в `examples/experiment.xml`.

### Ошибки

```
$ echo 'var A #[B];' | bin/confxml
confxml: 1:7: undefined constant "B"

$ echo 'var A (1,);' | bin/confxml
confxml: syntax error: 1:10: unexpected token ")" ...
```

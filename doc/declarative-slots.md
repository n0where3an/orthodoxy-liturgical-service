# Декларативные слоты: перенос порядка песнопений из Go в YAML

Состояние на 2026-12-21.

## Что сделано (пилот: Светлая седмица)

- `internal/liturgy/seq.go` — движок декларативных слотов. Слот правила задаётся
  либо `from:` (обработчик на Go, как раньше), либо:
  - `seq:` — список элементов по порядку;
  - `cases:` — альтернативы, побеждает первая, чей `when` истинен (ни одной — слот пуст);
  - `let:` — именованные CEL-значения слота.
- Элемент: один текст (`choir`, `reader`, `priest`, `litanist`, `ref` без исполнителя;
  `repeat`), цикл `each: {var, index, in}` с вложенным `seq`, группа `seq` (обычно под
  `when`), либо вычисление, оставленное в Go: `lord_i_call` (стихиры со стихами,
  `licWithVerses`), `prokeimenon` (`prokeimenonBlock`, `once: true` — `prokeimenonOnce`),
  `readings` (чтение дня с возглашениями, `extra` — дополнительные чтения).
- Строки содержат CEL в `${…}`; `when`, `in`, `let` — CEL. Доступны переменные правил
  (dayEnv), `service`, `praises_verses`, `let` и переменные цикла; функции
  `ints(a, b)`, `ids(prefix, list)`, `fill(list, n)`, `last(list, n)`.
- Всё компилируется при загрузке правил (`LoadRules`): опечатка в выражении — ошибка
  запуска, а не конкретной даты. Опечатки в id текстов по-прежнему видны только при рендере.
- `data/rules/pascha.yaml`, `data/rules/hours.yaml`: все слоты `from: paschal` переписаны;
  для песней канона и слотов вечерни Фомина используются YAML-якоря (`&ode`, `<<: *ode`).
- `internal/liturgy/pascha.go`: обработчики `paschalSlot`, `paschalOde`, `brightVespers`
  удалены, остались константы `paschal`, `risenTroparion` (используются Благовещением).
  В `rules.go` убран `case "paschal"`.
- `internal/liturgy/seq_test.go` — тесты движка.

## Проверка

- Эталон до/после: 2024–2035 гг., дни −1…+8 от Пасхи, все службы (кроме mark_chapters),
  7 наборов параметров — 8400 планов и 4800 HTML-страниц (cu, kliros/laity).
  Различий 0, включая тексты ошибок. Временная утилита (`internal/zzgolden`) удалена;
  пересоздать: цикл по датам/службам/параметрам, `Planner.Plan` → JSON и `Generator.Generate`
  → HTML, сравнить два прогона (около 22 минут на прогон).
- `go test ./...` — ok; golangci-lint по новым файлам — без замечаний.

## Оценка пилота

Лучше: порядок виден сразу, комментарии по уставу рядом с текстами, особые дни явные,
ошибки выражений ловятся при загрузке.
Хуже: 9-я песнь — цепочка тернарных операторов; CEL внутри строк без подсветки;
YAML-якоря с `<<` неочевидны; ~300 строк YAML вместо 260 строк Go плюс движок (555 строк).

## Что переводить дальше

Критерий: чин одного дня с порядком по уставу и текстами из одной книги — переводить;
выбор и совмещение по Минее, Октоиху, гласу, знаку — оставить в Go.

### Переводить (~1500 строк Go)

| Обработчик | Строк | Служба |
|---|---|---|
| `gt_*` great_thursday.go | 188 | Великий четверг |
| `gf_*` great_friday.go | 223 | Великая пятница |
| `gs_*` great_saturday.go | 340 | Великая суббота |
| `vv_*`, `vm_*` palm_vigil.go | 148 | Вербное воскресенье |
| `lz_*` lazarus_matins.go | 69 | Лазарева суббота |
| `ak_*` akathist_matins.go | 73 | Утреня с акафистом |
| `bridegroom` bridegroom_matins.go | 100 | Утрени Жениха |
| `royal` royal_hours.go | 104 | Царские часы |
| `eve` eve_liturgy.go | 201 | Вечерня с литургией свт. Василия в навечерие |
| `thomas` thomas.go | ~80 из 104 | Фомина неделя |

В Фоминой остаются в Go `gospel` (1-е воскресное Евангелие через `sundayMatinsSlot`) и канон
(стихи песней `f.OdeVerses`); `lord_i_call`, `troparia`, `lord_i_call_glory_now` требуют
доступа к Минее следующего дня (`NextMenaion`).

### Частично

- `lh_*` (часы Великого поста): тропарь и кондаки — в YAML; таблицы кафизм
  (`lentHourKathisma`) — в данные, а не в последовательность.
- `great_canon`: седальны и Блаженны — простые списки; распределение канона по вечерам — Go.
- `lent_monday`: Триодь со святым Минеи — отложить на конец.

### Оставить в Go

- Примитивы: `menaion`, `feast`, `feast_and_menaion`, `unit`, `lection`, `none`.
- Рядовые, воскресные, праздничные: `matins_*`, `sm_*`, `sv_*`, `sv_combined_*`, `gv_*`,
  `gm_*`, `vespers_*`, `lit_*`, `af_*`, `afp_*`, `ap_*`, `compline_*`, `midnight_*`,
  `sunday_hours` — алгоритм выбора, не порядок.
- Постовые совмещения: `lm_*`, `lent_vespers`, `lent_saint`, `tv_*`, `triodion_hours`, `pm_*`.
- Благовещение: `ann_vigil`, `annunciation`, `annunciation_hours`, `ann_weekday`, `ann_typika`.
- `typika` (храм, святой), `mark_chapters` (выбор глав).

## Доработки движка до перевода

1. Чтение книги дня с обязательностью: `tp('matins.sedalen')` с ошибкой
   «Triodion great_thu: no matins.sedalen» (заменяет связку `tp` + `need`).
2. `numbered(prefix)` с проверкой количества.
3. `tone(id)` из `f.Tones` для прокимнов.
4. Действие `canon:` (ирмос ×N, тропари с припевом до N, катавасия); сейчас эту логику
   делят Вербное и Великий четверг через `palmCanon`.

## Порядок

1. Доработки движка + Лазарева суббота и Вербное (проверка `canon:`).
2. Страстная седмица.
3. Царские часы и навечерие.
4. Фомина неделя.

После каждого шага — сверка с эталоном (для Страстной: дни −8…−1 за несколько лет).

## Не закоммичено

```
git add internal/liturgy/seq.go internal/liturgy/seq_test.go internal/liturgy/rules.go \
  internal/liturgy/pascha.go data/rules/pascha.yaml data/rules/hours.yaml doc/declarative-slots.md
git commit -m "liturgy: declarative slots (seq/cases in rules); Bright Week moved from Go to pascha.yaml"
```

Изменение `.gitignore` (`*.-`) — отдельное, в этот коммит не входит.

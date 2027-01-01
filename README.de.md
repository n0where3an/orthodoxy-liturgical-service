# orthodoxy-liturgical-service

Generator der Gottesdienstfolgen des orthodoxen Tageszyklus nach dem
Russischen Typikon: Für ein gegebenes Datum stellt er den Gottesdienst aus den
Texten des Horologions, des Hieratikons, des Oktoechos, des Menaions (Monats-
und Allgemeines Menaion), des Hirmologions, des Psalters, des Apostels und des
Evangeliums zusammen.

[Русская версия (основная)](README.ru.md) · [English](README.en.md) · [Inhalt](README.md)

## Schnellstart

Benötigt: Go, PostgreSQL, `unrar`, eine lokale Kopie von orthlib.ru.

```sh
cp .env.example .env            # DATABASE_URL, ORTHLIB_DIR, PONOMAR_DIR
scripts/extract-orthlib.sh      # RAR-Archive -> var/orthlib/*.hip
go build -o var/ ./cmd/liturgy-admin ./cmd/liturgy ./cmd/liturgy-web
# oder mit CMake: cmake -S . -B build && cmake --build build && cmake --install build
#   -> /opt/orthodoxy-liturgical-service/{bin,conf}; Konfiguration conf/liturgy.env, Tests: ctest --test-dir build
var/liturgy-admin migrate
scripts/extract-english.sh      # Coverdale PDF -> var/english/coverdale.txt (optional)
scripts/extract-german.sh       # Bücher der OBKD (PDF) und die Stunden (DE_HOURS_PDF, DE_SITE_DIR, auch aus .env) -> var/german (optional)
scripts/extract-st-sergius.sh   # Bücher von st-sergius.org (PDF) -> var/st-sergius (optional: Zivilschrift)
var/liturgy-admin import -v           # kirchenslawischer Korpus (Lesungen, wenn PONOMAR_DIR gesetzt ist); Englisch, wenn ENGLISH_MD_DIR / coverdale.txt; Deutsch, wenn var/german existiert
var/liturgy plan   -date 2026-11-12 -service first_hour      # Plan des Gottesdienstes als JSON
var/liturgy render -date 2026-11-18 -service third_hour -mode kliros -o var/2026-11-18-cu-hour_third-kliros.html
var/liturgy-admin temples                                 # Liste der Kirchenpatrozinien für -temple
```

Die deutschen Texte stammen aus den Gottesdienstbüchern der Orthodoxen
Bischofskonferenz in Deutschland (OBKD, liturgie.obkd.de, PDF; das Verzeichnis
wird in `DE_PRAYER_DIR` angegeben). Sie werden nicht im Projekt gespeichert:
Der Importer schneidet sie aus den lokal vorliegenden Büchern anhand der ersten
und letzten Wörter aus, die in `data/german/units.yaml` angegeben sind. Nicht
übersetzte Texte erscheinen kirchenslawisch.

### Server starten

Starten Sie nach dem Import das Backend und die Website in getrennten Terminals. Das Backend lauscht standardmäßig auf `127.0.0.1:8080`. Öffnen Sie die [Website](http://127.0.0.1:8081/).

```sh
var/liturgy serve
var/liturgy-web
```

Wenn das Backend Port `9090` verwendet, geben Sie denselben Port in der Renderer-URL der Website an.

```sh
var/liturgy serve -port 9090
var/liturgy-web -backend http://127.0.0.1:9090
```

`-port` akzeptiert Werte von 1 bis 65535 und überschreibt nur den Port in `-addr Host:Port`. Die Adresse der Website legen Sie separat mit `liturgy-web -addr 127.0.0.1:8081` fest.

## Gottesdienste und Parameter

Gottesdienste: `vespers` (Abendgottesdienst, Vesper), `compline` (Komplet: Kleine Komplet, an den vorgesehenen Tagen Große Komplet), `midnight_office`
(Mitternachtsgottesdienst), `matins` (Morgengottesdienst, Orthros;
ohne `-standalone` mit der Ersten Stunde verbunden), `first_hour`, `third_hour`,
`sixth_hour`, `ninth_hour` (Stunden), `typika` (Typika), `liturgy` (Göttliche Liturgie des hl. Johannes
Chrysostomos, an den vorgesehenen Tagen des hl. Basilius des Großen). Vesper und Komplet werden mit dem Datum des Tages angegeben, zu dem
sie gehören: Sie werden am Vorabend gefeiert. Was genau
unterstützt wird, steht im Abschnitt [Abdeckung](#abdeckung).

| Parameter | Bedeutung |
|---|---|
| `-date JJJJ-MM-TT` | Datum nach dem bürgerlichen (neuen) Kalender; `-julian` — nach dem alten |
| `-service` | `vespers`, `compline`, `midnight_office`, `matins`, `first_hour` … `ninth_hour`, `typika`, `liturgy` |
| `-reader` | Ordnung ohne Priester (Leserordnung) |
| `-deacon` | die Ektenien spricht ein Diakon |
| `-standalone` | die Stunde für sich (gewöhnlicher Anfang, Entlassung); standardmäßig werden die Stunden verbunden, wie in den Gemeinden üblich |
| `-typikon` | nach dem Typikon, wo die Gemeindepraxis abweicht: Der Kanon des Orthros wird mit den Versen der biblischen Oden gesungen; im Sommer am Sonntag statt des Polyeleos das 17. Kathisma |
| `-litiya` | die Litia singen, wo das Menaion sie dem Vorsteher überlässt («аще изволит настоятель пети литию»: 6., 9. und 18. Oktober, 16. November, 20. Juli a. St.). Der Dienst wird zur Vigil: Litia und Segnung der Brote in der Vesper, der Orthros unmittelbar danach. Andere Tage ändern sich nicht |
| `-psalmody short\|sung\|read` | Psalmverse vor der ersten Stichire dort, wo der Anfang gesungen wird: bei «Господи, воззвах» („Herr, ich rufe zu Dir“) ab «Положи, Господи, хранение» („Setze, Herr, eine Wache meinem Munde“), bei den Lobpsalmen (Ainoi), wenn die Doxologie gesungen wird — `short` (Standard: gleich zum Vers der ersten Stichire), `sung` (gesungen) oder `read` (gelesen). Wird die Doxologie gelesen, werden die Lobpsalmen gelesen |
| `-temple <id>` | wem die Kirche geweiht ist: id aus `liturgy-admin temples` (`data/calendar/temples.yaml`) oder ein Menaion-Tag `me.MM.TT`; Troparion und Kondakion der Kirche in der Liturgie, ihr Kanon im Samstagsorthros ⁹ |
| `-lang cu\|cu-civil\|en\|de`, `-lang2 cu\|cu-civil\|en\|de` | Sprache und parallel eine zweite Sprache (nicht übersetzte Texte erscheinen kirchenslawisch) |
| `-mode laity\|kliros\|seminarian` | für Betende, für den Kliros oder für Seminaristen (Erläuterungen auf Russisch) (`render`, `serve`) |

Der Webserver nimmt dieselben Parameter in der Anfrage entgegen
(`?date=…&service=…&mode=…&temple=…&psalmody=…`).

Der kirchenslawische Text ist in Unicode; benötigt werden die Schriften
Ponomar Unicode oder Monomakh.

Am Rand ist vermerkt, aus welchem Buch der Text stammt: Horologion, Menaion,
Allgemeines Menaion, Oktoechos, Hieratikon, Psalter, Hirmologion, Apostel,
Evangelium. Die Markierung steht dort, wo das Buch wechselt; kurze
Verbindungsstücke («Слава» („Ehre“), «И ныне» („Und jetzt“), «Аминь», dreimal
«Господи, помилуй» („Herr, erbarme Dich“), Ausrufe, Kehrverse, Verse vor den
Stichiren) unterbrechen sie nicht. Allgemeine Texte (Trishagion, «Приидите,
поклонимся» („Kommt, lasst uns anbeten“), Glaubensbekenntnis, «Господи,
помилуй» 12- und 40-mal) werden mit dem Buch des Gottesdienstes selbst
markiert: in der Liturgie mit dem Hieratikon, sonst mit dem Horologion. Auf
schmalen Bildschirmen steht die Markierung über dem Text.

## Quellen und Regeln

**Hirmologion** (`orthlib.irmologion`):
- **Biblische Oden** — in drei Reihen: alltägliche, «в недели и праздники»
  („an Sonntagen und Festen“), Fastenzeit (`ir.ode.<ode>.<reihe>.<n>`), mit
  Markierung der Stellen «на 14 / 8 / 6 / 4» („auf 14 / 8 / 6 / 4“).
- **Kehrverse der 9. Ode an Festen** (`ir.pripev.<fest>.*`): Statt
  «Честнейшую» („Die Du geehrter bist als die Cherubim“) hat jedes Troparion
  seinen eigenen Kehrvers; am Fest selbst, zum Abschluss, an der Synaxis der
  Gottesgebärerin und an der Synaxis des Vorläufers («якоже на самый
  праздник» („wie am Fest selbst“); beim Kanon des Vorläufers — seine eigenen
  Kehrverse), an der Beschneidung des Herrn (01.01) und an den Drei Hierarchen
  (01.30) — eigene, wo das Menaion es so vorschreibt.
- **Hirmen nach Tönen** (`ir.irmos.<ton>.<ode>.<n>`, 01glas–08glas): Mit ihnen
  werden die Hirmen ergänzt, die Oktoechos, Menaion und Triodion nur mit den
  Anfangsworten angeben («ирмос: Яко по суху:») — derselbe Hirmos derselben
  Ode, zuerst im eigenen Ton; Abkürzungen und Lesarten («прпдбным» /
  «преподобным») nach den ersten Wörtern, wenn diese einen einzigen Hirmos
  bezeichnen (`Meta.completed_from`). Ergänzt sind etwa 200 Hirmen; mehrdeutige
  (derselbe Anfang bei mehreren Hirmen eines Tons) bleiben Anfangsworte, mit
  einer Warnung beim Import.

**Ordnung des Gottesdienstes nach dem Zeichen des Heiligen im Typikon:**
- **Schwarzes Zeichen (Gottesdienst mit sechs Stichiren) und ohne Zeichen:**
  alltägliche Oden, Katavasia nach der 3., 6., 8. und 9. Ode, die Doxologie
  wird gelesen, die Lobpsalmen werden gelesen.
- **Rotes Zeichen** (Große Doxologie gesungen, Polyeleos, Vigil) sowie
  Sonntage, Feste, Vorfeiern und Nachfeiern: Oden «в недели и праздники»,
  Katavasia nach jeder Ode.
- **Die Zeichen stammen aus dem Monatskalender des Typikons** (Kap. 48,
  `ty.<MM>.<TT>.sign.<N>` — für jedes Gedächtnis des Tages): `<(:.>` schwarz —
  Gottesdienst mit sechs Stichiren; dasselbe Zeichen rot — mit Großer
  Doxologie; rotes `+` — Polyeleos; `\+/` — Vigil für einen Heiligen (mittleres Fest, Kap. 47: «крст с полукружием… бдение совершается» („Kreuz mit Halbkreis … die Vigil wird gefeiert“));
  `(+)` — Vigil; ohne Zeichen. Die Ordnung des Tages richtet sich nach dem
  höchsten Zeichen seiner Gedächtnisse.
- **Menaion** («славословие великое» („Große Doxologie“),
  `me.<tag>.matins.great_doxology`) wird nur in Vorfeier und Nachfeier
  berücksichtigt, die kein eigenes Zeichen haben, sowie wenn das Typikon nicht
  im Korpus ist. Wo das Menaion die Große Doxologie vorsieht, das Typikon aber
  ein schwarzes oder gar kein Zeichen gibt (10.14, 10.21, 05.29, 06.01…),
  entscheidet das Typikon.
- **Rotes Zeichen im alltäglichen Orthros:** nach der 9. Ode «Свят Господь
  Бог наш» („Heilig ist der Herr, unser Gott“), bei den Lobpsalmen die
  Stichiren des Heiligen, die Große Doxologie wird gesungen, keine Aposticha.

**Kathismen — nach dem «Устав о Псалтири»** („Ordnung über den Psalter“) des
Psalters mit Folgeordnung (Следованная Псалтирь):
- Sommer- und Winterordnung;
- an einem Fest in der Winterordnung zwei Kathismen im Orthros, das dritte in
  der Vesper desselben Tages.

**Allgemeines Menaion** (`orthlib.obschminea`, Schlüssel `om.<rang>.*`): Was
im Menaion-Tag fehlt, wird dem Gottesdienst für einen Heiligen desselben
Ranges entnommen:
- **Was übernommen wird:**
  - an jedem Tag — Troparion, Kondakion, Sedalion nach der 3. Ode. Nicht
    ergänzt werden Tage, an denen das Menaion «тропарь праздника» („Troparion
    des Festes“) vorschreibt (Vorfeier, Nachfeier), und Zusatzgottesdienste
    (`me.MM.TTp`);
  - an einem Tag mit Zeichen (Große Vesper) — allgemeine Parömien (Kap. 39),
    Aposticha, Prokimenon des Orthros, in der Liturgie Prokimenon, Apostel,
    Alleluja, Evangelium und Kommunionvers (Kap. 40).
- **Wie der Rang des Heiligen bestimmt wird:**
  1. nach dem eigenen Verweis des Tages («на литургии служба
     преподобническая», «чтения три стительская», «евангелие стительское» —
     etwa „in der Liturgie der Gottesdienst für einen Mönchsheiligen“);
  2. sonst nach seinem Apostel und Evangelium;
  3. sonst nach der Überschrift: an einem Tag mit Zeichen nach dem letzten
     Gedächtnis (das russische Menaion stellt seinen Heiligen mit festlichem
     Gottesdienst hinter die griechischen), an einem einfachen Tag nach dem
     ersten.
- **Vermerke:** Übernommenes ist mit `copied_from` gekennzeichnet, und wenn
  der Rang aus der Überschrift erschlossen wurde, zusätzlich mit
  `rank_from_title`.

**Katavasia des Sonntagsorthros** — nach den Zeiten des Jahres, aus
`data/calendar/katavasia.yaml`. **Kirchenpatrozinien** —
`data/calendar/temples.yaml`.

## Abdeckung

✅ unterstützt · ⚠️ teilweise (siehe Anmerkung) · ❌ noch nicht (der
Gottesdienst meldet «ещё не реализовано» („noch nicht implementiert“)) · — wird
an diesem Tag nicht gefeiert.
Vesper und Komplet stehen bei dem Tag, zu dem sie gehören: Sie werden am
Vorabend gefeiert. Typika — der Gottesdienst anstelle der Liturgie an Tagen
ohne Liturgie (nach den Königlichen Stunden, an Werktagen ohne Fest und in der Großen Fastenzeit ²⁰).

### Gewöhnliches Jahr (Menaion und Oktoechos)

| Tag | Vesper | Komplet ⁶ | Mitternachts-<br>gottesdienst ⁷ | Orthros | Stunden | Typika | Liturgie |
|---|---|---|---|---|---|---|---|
| Werktag (Mo–Fr), Heiliger ohne Zeichen | ✅ alltägliche (für Mittwoch und Freitag «Jetzt» bei «Herr, ich rufe» und bei den Aposticha das Kreuztheotokion des Menaions) | ✅ Kleine | ✅ alltäglicher | ✅ alltäglicher | ✅ | ✅ ²⁰ | ✅ |
| Werktag, Heiliger mit Zeichen (Polyeleos, Vigil) | ✅ Große / Vigil ¹ | ✅ / — bei Vigil | ✅ / — bei Vigil | ✅ festlicher ² | ✅ | ❌ | ✅ |
| Werktag in der Nachfeier oder am Abschluss | ✅ alltägliche | ✅ Kondakion des Festes | ✅ alltäglicher | ✅ ⁵ | ✅ | ❌ | ⚠️ ⁸ |
| Unbewegliches Hochfest (der Zwölf Hochfeste) an einem Werktag | ✅ Vigil | — | — | ✅ festlicher | ✅ | ❌ | ✅ |
| Samstag (jeder) | ✅ alltägliche oder Vigil (am Freitagabend) | ✅ (am Freitagabend) | ✅ samstäglicher | ⚠️ ⁹ | ✅ | ⚠️ ²⁰ | ⚠️ ⁴ |
| Sonntag, Heiliger ohne Zeichen | ✅ Vigil mit Litija bei `-typikon -temple <id>` | ✅ (wo keine Vigil ist) | ✅ sonntäglicher | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sonntag, Heiliger mit Zeichen | ✅ Vigil (mit Litija, wenn das Menaion sie hat) | ✅ / — bei Vigil | ✅ sonntäglicher / — bei Vigil für den Heiligen | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sonntag in der Nachfeier oder am Abschluss | ✅ Vigil | ✅ Kondakion des Festes | ✅ sonntäglicher | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sonntag mit eigenen Lesungen (vor und nach der Kreuzerhöhung, der Geburt Christi — der heiligen Väter —, der Theophanie) | ✅ | ✅ | ✅ sonntäglicher | ✅ | ✅ ¹⁰ | ❌ | ✅ ¹¹ |
| Herrenfest am Sonntag (Kreuzerhöhung, Begegnung des Herrn, Verklärung) | ✅ Vigil | — | — | ✅ festlicher | ✅ | ❌ | ✅ |
| Fest der Gottesgebärerin am Sonntag | ✅ Vigil | — | — | ✅ ³ | ✅ Troparion der Auferstehung, «Слава» des Festes; Kondakien der Auferstehung und des Festes im Wechsel (ab der Ersten Stunde das der Auferstehung) | ❌ | ✅ |
| Geburt Christi, Theophanie und ihre Vortage (Königliche Stunden) | ✅ Vortag: werktags mit der Liturgie, am Samstag und Sonntag getrennt ¹³ | ✅ Große, mit Litija ¹⁴ | — am Fest | ✅ ¹⁵ | ✅ Königliche ¹³ | ✅ nach den Königlichen Stunden ¹³ | ✅ Fest ¹², Vortag ¹³ |
| 25. Mai, 13. September und 20. November (Zeichen, aber keine Lesungen im Menaion) | ❌ | ✅ | ✅ | ⚠️ nicht am 25. Mai und nicht am Sonntag, 20. November | ✅ | ❌ | ❌ |
| Vesper zum zweiten Tag eines Festes an Werktagen (26. Dezember, 7. Januar, 7. August, 15. September) | ✅ Große: ohne Kathisma, das große Prokimenon mit seinen Versen | — | — | — | — | — | — |

¹ Im Menaion fehlende Lesungen werden dem Allgemeinen Menaion nach dem Rang des Heiligen entnommen.

² Erforderlich ist das Morgenevangelium im Menaion (oder «евангелие святительское /
преподобническое» („Evangelium für einen Hierarchen / einen Mönchsheiligen“)). Der Kanon nach Kap. 11 des Typikons («аще ли поется стаго
полиелей: тогда не поется октоих» („wird aber der Polyeleos eines Heiligen
gesungen, so wird der Oktoechos nicht gesungen“)): Kanon der Gottesgebärerin (der dritte Kanon
des Sonntagsorthros des Tons) mit Hirmos, dann der des Heiligen; gibt das Menaion einen eigenen
Kanon der Gottesgebärerin (Vigil, Kap. 47) oder einen Kanon der Vorfeier — dieser; Katavasia nach
jeder Ode — der Hirmos des letzten Kanons.

³ Oktoechos zusammen mit dem Menaion: Morgenevangelium aus den 11 Auferstehungsevangelien (gezählt ab dem
Sonntag Allerheiligen), «Ангельский собор» (Evlogitaria), Hypakoë, Anabathmoi und Prokimenon des Tons;
Katavasia nach den Zeiten des Jahres.

⁴ Nach Kap. 12 des Typikons («Бог Господь» („Gott ist der Herr“)): «Апостоли, мученицы», Troparion und
Kondakion des Heiligen oder «Помяни, Господи», «Со святыми упокой», «Яко начатки»;
Prokimenon, Apostel, Alleluja, Evangelium und Kommunionvers des Heiligen — vor denen
des Tages. Am Demetrios-Gedenksamstag der Verstorbenen (letzter Samstag vor dem
26. Oktober; fällt er auf ein großes Fest — Polyeleos und höher nach dem
Typikon, Große Vesper im Menaion —, dann einen Samstag früher) nach denen des Tages — für die Verstorbenen: Prokimenon «Души их во благих
водворятся» („Ihre Seelen werden im Guten wohnen“), Apostel (1 Thess, Perikope 270), Evangelium (Joh, Perikope 16), Allelujavers
und Kommunionvers «Блажени, яже избрал» („Selig, die Du erwählt hast“).

Zu den Seligpreisungen gibt es in allen acht Tönen sechs Troparien des
Oktoechos. Wenn das Menäon eine Ode angibt, gehen vier Troparien des Heiligen
den vier des Oktoechos voraus. Zum Samstag in der Nachfeier siehe ⁸.

Die Liturgie am Gedenksamstag vor Pfingsten folgt dem Pentekostarion.
Wie am Samstag vor dem Sonntag des Fleischverzichts ¹⁶ werden die Oden 3
und 6 zu den Seligpreisungen gesungen. Die Lesungen sind Apg 51, 1 Kor 163
sowie Joh 67 und 21 (Perikopennummern).

⁵ Wie es das Menaion des Nachfeiertages gibt: «Бог Господь» — Troparion des Festes
zweimal, «Слава» des Heiligen, «И ныне» des Festes (ohne Troparion des Heiligen — das des Festes
dreimal); Sedalien des Festes; Kanon des Festes mit Hirmos auf 8 und der des Heiligen auf 4,
ohne Oktoechos; Katavasia nach jeder Ode — nach den Zeiten des Jahres oder die Hirmen
des Festes; nach der 3. Ode Kondakion des Heiligen und Sedalion, nach der 6. Kondakion und Ikos
des Festes; Exapostilarion, «Слава, и ныне» des Festes; bei den Aposticha die Stichiren
des Festes; «Честнейшую» wird gesungen (Kap. 20). Nachfeiertage mit Großer Doxologie (Synaxis
des Vorläufers am 7. Januar u. a.: im Menaion eigene Lobstichiren) — ohne Aposticha, mit
Lobstichiren und Großer Doxologie; die Kondakien des Menaions in seiner Reihenfolge (nach der 3.
Ode das vorletzte mit Ikos und Sedalion, nach der 6. das letzte mit Ikos), in der
9. Ode die Kehrverse des Festes, wo das Menaion «якоже на самый праздник» vorschreibt (26.
Dezember, 7. Januar), sonst «Честнейшую». Synaxis der Gottesgebärerin (26. Dezember) — nach dem
Menaion: Gottesdienst der Geburt Christi (Kanones des Festes auf 12, Exapostilarion dreimal), Sedalien und
Lobstichiren des Tages, nach der 3. Ode Kondakion, Ikos und Hypakoë des Festes, nach der 6. — «Иже
прежде денницы» (Kondakion und Ikos sind laut Manifest aus dem Menaion ausgeschnitten). Abschluss an einem
Werktag — «вся служба праздника» („der ganze Gottesdienst des Festes“) ohne Polyeleos und Evangelium: Troparion des Festes
dreimal, Sedalien des Festes, Psalm 50 wird gelesen, Kanones des Festes, Katavasia
nach dem Menaion (Hirmen des ersten Kanons; am 12. September und 13. August «Крест начертав»), nach der 3.
Ode Sedalion (Hypakoë), nach der 6. Kondakion und Ikos des Festes, in der 9. Ode die Kehrverse
des Festes, Exapostilarion zweimal, Lobstichiren des Festes, Große Doxologie, Troparion
des Festes; der Heilige des Tages wird nicht gesungen. Ebenso die Vesper (ohne Einzug und Lesungen,
Stichiren des Festes auf 6, Prokimenon des Tages, Aposticha und Troparion des Festes; am Freitagabend
«И ныне» das Dogmatikon des Tons), die Komplet und die Stunden. Samstag der Nachfeier und Abschluss am Samstag ebenso, mit den Kathismen 16 und 17 (der Oktoechos wird nicht gesungen, nach der 3. Kathisma kein Sedalen). Abschluss der Einführung der Gottesgebärerin in den Tempel (25. November), wo das Menaion
einen eigenen Orthros mit den Heiligen gibt, — wie ein Nachfeiertag mit Großer Doxologie.

Ein Nachfeiertag mit einem Heiligen mit Polyeleos oder Vigil, dessen Gottesdienst das Menaion
nach dem des Tages abdruckt (9. September — hl. Joseph von Wolokolamsk, 9. Januar — hl. Philipp,
12. Januar — hl. Sava von Serbien, 4. Februar — hl. Fürst Georg, 16. August — Vigil des nicht von
Menschenhand gemachten Bildes, 23. November — hl. Alexander Newski), wird nach diesem
Gottesdienst verbunden: zu «Бог Господь» das Troparion des Festes zweimal, «Слава» das des
Heiligen, «И ныне» das des Festes (am 9. September auch das Troparion der Gotteseltern); die
Sedalen, der Polyeleos, das Prokimenon, das Evangelium und die Stichira nach Psalm 50 des Heiligen;
der Kanon des Festes mit dem Irmos und der des Heiligen (am 12. Januar und 4. Februar, wo der
Gottesdienst des Heiligen eigenständig ist, der Kanon des Festes statt des Kanons der
Gottesgebärerin), die Katavasia des Festes (9. September «Крест начертав»); nach der 3. Ode
Kontakion und Ikos des Festes und das Sedalen des Heiligen, nach der 6. Kontakion und Ikos des
Heiligen; das Exapostilarion des Heiligen, «Слава, и ныне» das des Festes; die Lobstichiren des
Heiligen, «И ныне» die des Festes; die große Doxologie. Mit Vigil folgt der Orthros unmittelbar
auf die Vesper.

⁸ Werktage und Samstag der Nachfeier sowie Abschluss: Seligpreisungen aus dem Kanon des Festes (3.
Ode) und des Heiligen (6.) oder nach dem Menaion; bei Herrenfesten der Einzugsvers «Спаси
ны, Сыне Божий, [Kehrvers des Festes]»; Troparion des Festes, der Kirche und des Heiligen,
«Слава» Kondakion des Heiligen, «И ныне» des Festes (Kap. 52 des Typikons: in der Nachfeier eines Herrenfestes
ohne Troparion und Kondakion einer Herrenkirche, in der eines Festes der Gottesgebärerin — ohne die einer Kirche der
Gottesgebärerin); Prokimenon, Alleluja und Kommunionvers des Festes und des Heiligen,
Apostel und Evangelium der fortlaufenden Lesung und des Heiligen (am Samstag der Nachfeier ebenfalls zuerst
die fortlaufenden: «апостол и еиглие прежде субботы…, таже праздника»; samstägliche
Troparien entfallen — der Oktoechos wird nicht gesungen); Zadostojnik (Gesang anstelle von «Достойно есть») des Festes (in der Nachfeier der Geburt Christi und der Theophanie — «Любити убо
нам», «Недоумеет всяк язык» mit Kehrversen).

Nicht fertig: Nachfeiertage mit
eigenen Lesungen (Samstag nach der Kreuzerhöhung, nach der Geburt Christi, nach der Theophanie).

⁹ Samstag mit «Бог Господь» (Kap. 12 des Typikons), Heiliger ohne Zeichen: Troparion
des Heiligen zweimal, «Слава, и ныне» Theotokion; Kathismen 16 und 17, nach jedem eine kleine
Ektenie; nach dem 16. die Märtyrer-Sedalien des Oktoechos — zwei, nach dem 17. — zwei und
ein Totengesang (Nekrosimon); Kanon des Heiligen mit Hirmos, dann der Märtyrerkanon des Oktoechos (der Totenkanon
wird in der Komplet am Freitag gesungen), Katavasia — Hirmos des letzten Kanons;
Exapostilarion des Heiligen, «Слава» des Oktoechos «Иже и мертвыми и живыми», «И ныне»
Theotokion; die Lobstichiren des Oktoechos werden bei den Aposticha gesungen — drei Märtyrerstichiren
mit den Versen «Исполнихомся заутра», «И буди светлость», «Слава» Idiomelon
des Heiligen oder «Слава, и ныне» ihr Theotokion. Ein Heiliger mit Zeichen (Kap. 11)
wird nach seiner eigenen Ordnung gefeiert — mit Großer Doxologie (Kathismen 16 und 17, Sedalien des Menaions, wo
es sie gibt, sonst die Märtyrer-Sedalien des Oktoechos; bei den Lobpsalmen Stichiren des Heiligen, Große
Doxologie, keine Aposticha) oder mit Polyeleos und Vigil, wie an Werktagen; der Kanon
des Oktoechos für den Samstag wird nicht gesungen: «канон бцды прешедшия недели утренний» („der Kanon der Gottesgebärerin aus dem Orthros des vergangenen Sonntags“; der dritte
Kanon des Sonntagsorthros des Tons) mit Hirmos, dann der des Heiligen, und wenn das Menaion
selbst einen Kanon der Gottesgebärerin gibt («прилагается же и канон бцды», Kap. 47) — dieser;
Exapostilarion des Heiligen zweimal, «Слава, и ныне» Theotokion.

Der Kanon der Kirche am Samstag wird gesungen, wenn die Kirche mit `-temple` angegeben ist (Kap. 11–13 und 49).
Heiliger ohne Zeichen: Kanon des Heiligen, der Kirche, des Oktoechos für die Märtyrer; bei einem Heiligen mit sechs Stichiren, einer Herrenkirche oder
einer Kirche der Gottesgebärerin steht der Kanon der Kirche vor dem des Heiligen; bei zwei Heiligen entfällt der Kanon
einer Heiligenkirche. Große Doxologie und höher: Kanon einer Herrenkirche oder einer Kirche der Gottesgebärerin
statt «канон бцды», der einer Heiligenkirche entfällt. «Аллилуиа»: Kanon des Heiligen, der Kirche, des Oktoechos.
Samstage des Triodions (Fleischverzicht, Käsewoche, 1. bis 4. der Fastenzeit): der Kanon der Kirche zuerst, ohne
`-temple` an seiner Stelle der Kanon der Gottesgebärerin des vergangenen Sonntags. Am Patronatsfest selbst kommt
nichts hinzu.

Samstag mit «Аллилуиа» (Kap. 13 — ein Heiliger, dem das Menaion kein Troparion gibt; auch der
Demetrius-Samstag): statt «Бог Господь» das «Аллилуиа» im 2. Ton mit den Versen für die Entschlafenen und das
Troparion «Глубиною мудрости»; Psalm 118 mit seinen Troparien, Kanon des Heiligen und des Oktoechos für die
Märtyrer, nach der 3. Ode Sedalion des Heiligen, nach der 6. «Со святыми упокой» mit Ikos; Lobstichiren und
Aposticha des Oktoechos. Vesper: zu «Господи, воззвах» 3 Stichiren des Heiligen und 3 Märtyrerstichiren des
Oktoechos, «Слава, и ныне» das Dogmatikon des Tons, das Samstagsprokeimenon, die Aposticha des Oktoechos, die
Troparien «Апостоли, мученицы» und «Помяни, Господи» mit dem Theotokion. Die Stunden haben dieselben Troparien und
das Kontakion «Со святыми упокой». Die Liturgie hat dieselben Troparien und dasselbe Kontakion, dazu Prokeimenon,
Apostel, Evangelium, Alleluia und Koinonikon für die Entschlafenen nach denen des Tages.

Werktage und Samstage der Vorfeier (5. und 14. August, 7. und 13. September, 20. November, 20. und 22.–24. Dezember,
2.–5. Januar, 1. Februar): Troparion der Vorfeier zweimal, «Слава» des Heiligen, «И ныне» der Vorfeier — hat der
Heilige kein Troparion (5. und 14. August, 24. Dezember, 5. Januar), das der Vorfeier dreimal; die Kathismen des Tages
mit den Sedalien des Menaions nach den ersten beiden; Kanones des Menaions ohne Oktoechos, Kontakien in der
Reihenfolge des Menaions; die Doxologie wird gelesen, am 13. September (Kirchweihe der Auferstehungskirche) die Große
gesungen. Samstage der Nachfeier und des Festabschlusses: ⁵.

Tage, deren Dienst das Menaion nicht in der üblichen Ordnung druckt: der 1. August ist der Dienst des Kreuzes und
der Makkabäer mit Großer Doxologie; die danach gedruckte Vigil des Allbarmherzigen Erlösers wird mit
`-temple me.08.01m` gesungen (Kreuzverehrung und Wasserweihe fehlen in der Vorlage). Der 19. Oktober ist der Dienst
des Propheten Joel und des Märtyrers Varus; der Polyeleos-Dienst des hl. Johannes von Rila wird mit
`-temple me.10.19m` gesungen. Am 2. August, 28. und 29. Oktober und 21. Dezember richtet sich Vigil oder Polyeleos
nach dem Dienst, der dem des Tages angefügt ist (21. Dezember mit der Vorfeier der Geburt Christi).

Am 27. Juni, 28. Juli und 24. August druckt das Menaion zwei Dienste: gesungen wird der erste, der des einfachen
Heiligen; der zweite (Dank für den Sieg bei Poltawa, Ikone der Gottesgebärerin von Smolensk, hl. Petrus von Moskau) mit
`-temple me.06.27m`, `me.07.28m`, `me.08.24m`. Der 20. Juli (Prophet Elias) hat Polyeleos, eine Vigil mit `-litiya`
oder `-temple elijah`. Der 13. Dezember, 30. Mai, 10. Oktober und 29. Februar folgen der üblichen Ordnung; im Menaion
fehlende Texte stammen aus dem Allgemeinen und dem Festtagsmenaion.

1. September (Beginn der Indiktion, hl. Symeon, 40 Frauen; Kap. 48): werktags die Kanones der Indiktion, der Frauen
und des Heiligen, Katavasia «Крест начертав», Orthros ohne Polyeleos; am Sonntag entfällt der Dienst der Frauen, die
Kanones sind die der Auferstehung, der Gottesgebärerin, der Indiktion und des Heiligen. Der Polyeleos für eine Kirche
des hl. Symeon ist nicht umgesetzt.

Sonntag nach der Geburt Christi (26.–31. Dezember), Verwandte des Herrn: «Слава» ihr Troparion, «И ныне» das des
Festes; Kanon der Auferstehung auf 4, der Gottesgebärerin auf 2, des Festes und der Verwandten auf je 4 (am 26. und
31. Dezember ohne den der Gottesgebärerin, beide Kanones des Festes auf 6), Katavasia «Христос раждается»; ihr
Kondakion, Ikos, ihre Sedalien, ihr Exapostilarion und das «Слава» der Lobpsalmen. Fällt die Geburt Christi auf einen
Sonntag, wird ihr Dienst am Montag, dem 26. Dezember, mit dem Fest gesungen, nach dem Menaion dieses Tages: Vesper
(am Sonntagabend) mit dem großen Prokimenon, Komplet, Orthros (der erste Kanon des Festes auf 6, der zweite auf 4, der
der Verwandten auf 4, an der 9. Ode die Kehrverse), Stunden und Liturgie (ihr Apostel und Evangelium statt der
gewöhnlichen); einen Sonntag nach der Geburt Christi gibt es dann nicht.

Sonntäglicher Abschluss der Geburt Christi (31. Dezember): zu «Господи, воззвах» 3 Stichera der Auferstehung, 4
des Festes und 3 der Verwandten des Herrn (Joseph, David, Jakobus), Litia des Festes; der Theophanie
(14. Januar): 3 der Auferstehung, 1 des Anatolios und 6 des Festes.

Die Werktage nach den Sonntagen des Zöllners und Pharisäers und des verlorenen Sohnes sowie der Samstag vor
dem letzteren werden wie in der gewöhnlichen Zeit nach Oktoechos und Menaion gesungen. Bis zu diesem Samstag
gelten die winterlichen Kathismen: drei im Orthros, die 18. in der Vesper. Die Fleischwoche (nach dem Sonntag
des verlorenen Sohnes) ist erleichtert (Typikon, Kap. 17): zwei Kathismen im Orthros, die dritte in der Vesper,
keine Verse der biblischen Oden, auch nicht mit `-typikon`, kein Kanon der Gottesgebärerin in der Komplet.

Käsewoche, Montag bis Freitag (Triodion; Typikon, 30. Januar, 1. und 2. Februar). Montag, Dienstag und Donnerstag:
Dienst nach Oktoechos und Menaion, aus dem Triodion das Kathisma-Troparion nach der 2. Kathisma, die Dreioden und
die Aposticha; am Mittwochabend die Lesung aus Joel, drei Verbeugungen und Psalm 33; kein Kanon der
Gottesgebärerin in der Komplet, am Mittwochabend der Kanon des Heiligen des Käsesamstags. Mittwoch und Freitag:
«Аллилуиа», der ganze Kanon des Triodions, der Fastenschluss von Vesper und Orthros, Große Komplet. In den Tagen
der Begegnung des Herrn am Mittwoch und Freitag: «Бог Господь», drei Verbeugungen, die erste Dreiode des Orthros
in der Komplet; am Fest selbst gehen die Dreioden in die Komplet eines anderen Tages.

Verlegungen. Die Begegnung am Samstag vor dem Fleischverzicht: das Fest allein, der Dienst für die Entschlafenen am
Samstag davor (vor dem Sonntag des verlorenen Sohnes). Der 1. Februar an diesem Samstag: die Vorfeier am Freitag
mit Kyros und Johannes (31. Januar). Der 30. Januar, der 24. Februar und die übrigen Heiligen mit Polyeleos oder
Vigil (27. Januar, 4., 11., 12. Februar) gehen von diesem Samstag auf den Freitag, vom Mittwoch und Freitag der
Käsewoche auf den Vortag; der Heilige jenes Tages tritt an ihre Stelle. Ausdrücklich sagt das Typikon dies nur vom
30. Januar und 24. Februar. Vom Abschluss der Begegnung am Dienstag oder Donnerstag der Woche schweigt es: hier der
Kanon des Festes auf 6 mit den Dreioden, die Aposticha des Triodions und die gelesene Doxologie.

Samstag vor dem Fleischverzicht (und der Samstag vor dem Sonntag des verlorenen Sohnes, wenn der Dienst für die
Entschlafenen auf ihn fällt): in der Vesper die 18. Kathisma, die Märtyrerstichera des Oktoechos und die des
Triodions, statt des Prokimenons «Аллилуиа» im 8. Ton mit Versen, das Troparion «Глубиною мудрости»; in der Komplet
«Со святыми упокой» ohne Kanon — der Kanon für die Entschlafenen wird in der Panichida nach der Vesper gesungen; der
samstägliche Mitternachtsgottesdienst. Die Panichida steht am Ende der Vesper, nach der Ordnung des Trebnik (foma.ru):
Psalm 90, die große Ektenie für die Entschlafenen, «Аллилуиа» im 8. Ton, «Глубиною мудрости», «Благословен еси,
Господи» mit seinen Troparien, das Sedalion «Покой, Спасе наш», Psalm 50, der Kanon des Oktoechos für die
Entschlafenen im Ton der Woche (der des Samstags, nach dem Typikon «канон рядоваго гласа мертвых») mit dem Kehrvers
«Покой, Господи», nach der 3. Ode das Sedalion «Воистинну суета», nach der 6. das Kontakion «Со святыми упокой» mit
dem Ikos, die Troparien «Со духи праведных», die inständige Ektenie, die Entlassung «Живыми и мертвыми обладаяй» und
«Вечная память». Was orthlib nicht hat, schneidet der Import aus der Ordnung von foma.ru in HIP aus (`panikhida.hip` in
`FOMA_DIR`, Adressen in `data/foma/units.yaml`); es hat keine englische oder deutsche Übersetzung.

Käsesamstag (die heiligen Asketen): in der Vesper am Freitag ein Prokimenon, die Lesung aus Sacharja und ein zweites
Prokimenon, am Ende «Буди имя Господне» und Psalm 33; im Orthros der Kanon der Väter mit der 2. Ode und eigener
Katabasie und die Große Doxologie; in der Komplet der Kanon für die Entschlafenen des Tons. Mit einem
Polyeleos-Heiligen (12. und 24. Februar): Große Vesper und Polyeleos; in der Nachfeier der Begegnung: Kanon und
Katabasie des Festes.

Sonntage des Zöllners und Pharisäers, des verlorenen Sohnes, des Fleischverzichts und der Käsewoche: Oktoechos und
Triodion, dazu der Heilige, die Vorfeier, die Begegnung, die Nachfeier oder der Abschluss; mit einem Vigilheiligen und
an der Begegnung Litia und Segnung der Brote, mit `-typikon` und `-temple` die Stichera der Kirche in der Litia. Ab dem
Sonntag des verlorenen Sohnes hat der Polyeleos einen dritten Psalm, «На реках Вавилонских». In der Komplet steht das
Kontakion des Triodions. Das Typikon beschreibt diese Verbindungen für die Drei Hierarchen, den 24. Februar und die
Begegnung; die übrigen großen Heiligen folgen ihrem Muster, ebenso der 1. Februar am Käsesonntag und die Nachfeier der
Theophanie am Sonntag des Zöllners. Am 11. Januar am Sonntag des Zöllners (2010, 2037) verlegt das Typikon den Gottesdienst des hl. Theodosius:
gesungen wird die Auferstehung mit der Nachfeier und dem Triodion — zu «Господи, воззвах» Oktoechos, Nachfeier,
Triodion; im Kanon der der Auferstehung auf 4, der des Festes und des Triodions; in der Liturgie die Seligpreisungen
aus Oktoechos, Fest und Triodion, die Lesungen des Tages und des Festes, die Kontakien des Festes und des Triodions.
Es fehlt der Kanon des Heiligen, den das Triodion von diesen Sonntagen in die Komplet am Freitag verlegt.

¹⁰ Kap. 52 des Typikons: Troparion der Auferstehung, «Слава» — des Heiligen (ohne Troparion
des Heiligen — «Слава, и ныне»), «И ныне» — Theotokion der Stunde; Kondakion der Auferstehung.
Heiliger mit Zeichen (Große Doxologie und höher, Kap. 3–5): in der Ersten Stunde das Kondakion des Heiligen,
in den übrigen das der Auferstehung und das des Heiligen im Wechsel. In Vorfeier und Nachfeier
«Слава» — des Festes, Kondakion des Festes und der Auferstehung im Wechsel (mit einem großen
Heiligen — des Festes und des Heiligen). Sonntag der heiligen Väter: «Слава» — der Väter, Kondakion
der Väter und der Vorfeier im Wechsel («Рукописаннаго образа», in der
Vorfeier «Веселися, Вифлееме»); Sonntag nach der Geburt Christi: Troparien und
Kondakien des Festes und der Heiligen (David, Joseph, Jakobus) im Wechsel.

¹¹ Nach den Rubriken des Menaions (09.08, 09.15, 12.18, 12.26, 01.01, 01.07; im Korpus
`ms.<sonntag>.*`): Prokimenon, Apostel, Alleluja, Evangelium und Kommunionvers des Sonntags
— das Prokimenon des Tons entfällt (außer am Sonntag nach der Geburt Christi: «прокимен гласа: и
стых»); die Lesungen des Sonntags vor den fortlaufenden, die fortlaufenden — wenn sie nach der
Lesungstabelle vorgesehen sind (am Sonntag der Väter «ряд оставляется» („die fortlaufende Reihe entfällt“)), dann die des Heiligen. Sonntag
der Väter: Troparion der Auferstehung und der Väter (in der Vorfeier auch das der Vorfeier),
«Слава» Kondakion der Väter, «И ныне» der Vorfeier. Sonntag nach der Geburt Christi: Troparion
der Auferstehung, des Festes und der Heiligen, «Слава» Kondakion der Heiligen, «И ныне» des Festes. In der
Nachfeier der Geburt Christi und der Theophanie — deren Zadostojniks («Любити убо нам»,
«Недоумеет всяк язык»).

Am Sonntag der heiligen Väter werden zu den Seligpreisungen die
Auferstehungstroparien und die 3. Ode der Väter gesungen. Vom 20. bis
24. Dezember kommt die 6. Ode der Vorfeier hinzu. Am Sonntag nach der
Geburt Christi folgen auf die Auferstehungstroparien die vorgesehene Ode
des Festes und die 6. Ode von David, Joseph und Jakobus.

Fällt der Sonntag vor der Theophanie auf den 1. Januar, gehen in der
Basiliusliturgie die Sonntagslesungen denen der Beschneidung voran. Am
Samstag stehen die Lesungen der Beschneidung an erster Stelle. Die
Verlegungen regelt das Menaion am 26. Dezember. Am Samstag vor der
Kreuzerhöhung folgen bei einem Zusammentreffen mit dem Festabschluss der
Geburt der Gottesmutter die Festlesungen auf die Samstagslesungen.
Siehe ⁸ für die Samstage nach den Festen und ¹³ für die Vortage.

¹² Nach dem Menaion (12.25, 01.06): Liturgie des hl. Johannes Chrysostomos am Fest selbst,
wenn der Vortag ein Werktag ist (die Liturgie des hl. Basilius des Großen wird dann am
Vortag gefeiert); Antiphonen des Festes (Ps 110, 111, 109 und 113, 114, 117) mit
Kehrversen und Troparion, Einzugsvers («Из чрева прежде денницы», «Благословен
грядый»), Troparion und Kondakion des Festes, statt des Trishagion «Елицы во Христа
крестистеся» („Die ihr auf Christus getauft seid“), Prokimenon, Apostel (Gal, Perikope 209; Tit, Perikope 302), Alleluja,
Evangelium (Mt, Perikope 3; Perikope 6), Zadostojnik «Величай, душе моя… Любити убо
нам» / «…Недоумеет всяк язык», Kommunionvers, Entlassung «Иже в вертепе родивыйся» /
«Иже во Иордане креститися изволивый». Fällt das Fest auf Sonntag oder Montag
(Vortag am Samstag oder Sonntag) — Liturgie des hl. Basilius des Großen am
Fest selbst.

¹³ Vortag (Menaion, 24. Dezember, 5. Januar; 25. Dezember, 6. Januar). Königliche
Stunden — am Vortag, und wenn das Fest auf Sonntag oder Montag fällt, am
Freitag davor (an diesem Freitag ist dann keine Liturgie): In jeder Stunde eigene
Psalmen, «Слава» Troparion der Vorfeier, «И ныне» Theotokion der Stunde, Stichiren
(«Вифлееме, уготовися», «Днесь вод освящается естество») mit den Versen «Бог от
юга приидет» / «Сего ради помянух Тя», in der Neunten Stunde die Stichire des Kanonarchen,
Prokimenon, Parömie, Apostel, Evangelium, Kondakion der Vorfeier. Nach der Neunten Stunde
Typika (`-service typika`): Seligpreisungen ohne Troparien, Kondakion
der Vorfeier; am Vortag ohne Glaubensbekenntnis und mit «Достойно есть» („Wahrhaft würdig ist es“) und Entlassung
(es folgt die Liturgie), am Freitag — mit Glaubensbekenntnis, «Буди имя Господне» und Psalm 33.
Die Liturgie des werktäglichen Vortags — Vesper, verbunden mit der Liturgie des hl.
Basilius des Großen: «Господи, воззвах» — vier Stichiren zweimal auf 8 und «Слава,
и ныне», Einzug mit dem Evangelium, «Свете тихий» („Freundliches Licht“), Prokimenon des Tages (am Vortag
der Geburt Christi an einem Freitag das Große Prokimenon «Кто Бог велий»), 8 / 13 Parömien, nach der 3. und
6. singt der Leser das Troparion mit Versen («Тайно родился еси в вертепе», «Явился еси
в мире»), der Chor dessen Schluss; kleine Ektenie, Trishagion, Prokimenon, Apostel,
Alleluja, Evangelium des Vortags (die fortlaufenden Lesungen entfallen), «О Тебе радуется»; nach der
Liturgie der Geburt Christi vor der Kerze — Troparion und Kondakion des Festes. Am Vortag der
Theophanie nach dem Gebet hinter dem Ambo — Große Wasserweihe nach dem Menaion (6.
Januar): Troparien «Глас Господень на водах», «Днесь вод освящается», «Яко
человек», «Ко гласу вопиющаго»; drei Lesungen aus Jesaja, Prokimenon «Господь
просвещение мое», Apostel (1 Kor, Perikope 143 ab der Mitte), Alleluja, Evangelium
(Mk, Perikope 2); Friedensektenie mit Bitten für das Wasser (der Priester leise —
«Господи Иисусе Христе, Единородный Сыне»); «Велий еси, Господи» dreimal und
Weihegebet, «Сам и ныне, Владыко» dreimal; Gebet der Hauptneigung;
dreimaliges Eintauchen des Kreuzes mit dem Troparion «Во Иордане», Besprengung, «Слава, и
ныне» «Воспоим, вернии»; dann «Буди имя Господне». Die Texte sind aus dem Menaion ausgeschnitten
(wb.*). Am Fest selbst ist nach dem Typikon keine Wasserweihe vorgesehen.

Das Polychronion in der Neunten Königlichen Stunde fehlt noch.

Vortag am Samstag oder Sonntag (Königliche Stunden am Freitag): Liturgie
des hl. Johannes Chrysostomos zur gewohnten Zeit — am Sonntag die des Sonntags der heiligen Väter oder
vor der Theophanie (Anmerkung ¹¹), am Samstag die des Tages, mit Apostel und Evangelium
«прежде субботе пред Рождеством / Богоявлением, и потом ряд» und mit Troparion und
Kondakion der Vorfeier; am Abend Große Vesper für sich (`-service vespers`
mit dem Datum des Festes): «Блажен муж» („Selig der Mann“; am Samstagabend das ganze Kathisma, am Sonntag
— die erste Antiphon), «Господи, воззвах» auf 8, Einzug, Prokimenon des Tages, Parömien mit
Troparien, das Trishagion wird nicht gesungen — nach der kleinen Ektenie Prokimenon, Apostel,
Alleluja, Evangelium (der Geburt Christi — Gal, Perikope 207, Mt, Perikope 53), inständige
Ektenie und Abendektenie, ohne Aposticha; am Vortag der Theophanie nach dem Ausruf —
Große Wasserweihe (dieselbe Ordnung); Entlassung; nach der Entlassung Troparion und Kondakion
des Festes. Die Samstage vor der Geburt Christi und der Theophanie lesen überhaupt ihren eigenen Apostel
und ihr eigenes Evangelium vor den fortlaufenden; an Werktagen und Samstagen der Vorfeier in der Liturgie —
Troparion der Vorfeier und des Heiligen, «Слава» Kondakion des Heiligen, «И ныне»
der Vorfeier (Kap. 52: «дне же не глаголется»).

¹⁴ Große Komplet — nach dem Horologion: Ps 4, 6, 12, 24, 30, 90, «С нами Бог» („Gott ist mit uns“) mit
Versen (Jes 8–9), «День прешед», «Безплотное естество», «Верую», «Пресвятая
Владычице» und die übrigen Gebete, Troparien; Ps 50, 101, Gebet des Manasse, Troparien
«Помилуй нас, Господи»; Ps 69, 142, «Слава в вышних Богу». An der Geburt
Christi und der Theophanie (nach dem Menaion): Beginn mit dem Diakon, statt «Просвети очи
моя» — Troparion des Festes, statt «Помилуй нас, Господи» — Kondakion; nach «Слава в
вышних» Litija im Narthex: Stichiren der Litija, Ektenie «Спаси, Боже, люди Твоя»
(nach dem Hieratikon, wie in der Vesper), Aposticha, «Ныне отпущаеши» („Nun entlässt Du“),
Troparion des Festes dreimal (an der Theophanie — Segnung der Brote), «Буди имя
Господне», Psalm 33 — und der Orthros. In der Großen Fastenzeit, von der 2. bis zur 6. Woche, von
Montag bis Donnerstag abends: «Сподоби, Господи», Kanon an die Gottesgebärerin aus dem Oktoechos,
«Господи сил» mit Versen, «Господи, аще не быхом», Gebete, Gebet des hl.
Ephräm mit Metanien, «Нескверная», «И даждь нам», Vergebung, Ektenie
«Помолимся о великом господине».

Am Montag- bis Donnerstagabend der ersten Woche stehen Psalm 69 und
der jeweilige Teil des Großen Kanons des hl. Andreas von Kreta vor Psalm 4.
Der Kanon des Oktoechos entfällt. Als Datum gilt der folgende liturgische
Tag (Dienstag bis Freitag).

An den Sonntagabenden der Großen Fastenzeit, vom Sonntag des Käseverzichts
bis zum 5. (Triodion, Sonntag des Käseverzichts; Typikon, Kap. 49), die kleine
Komplet mit den Fastenverneigungen: drei Verneigungen bei «Слава в вышних» und
nach dem Trisagion, «Боже, ущедри ны» statt «Молитвами святых отец», das
Gebet des hl. Ephräm mit den Prostrationen, das Trisagion, zwölfmal «Господи,
помилуй», «Нескверная». Kein Kanon der Gottesgebärerin, da am Vorabend die
Vigil gefeiert wurde («аще было бдение, канон Богородице не глаголется»). Am
Abend des Sonntags der Orthodoxie der Kanon der heiligen Propheten von
Theophanes, 5. Ton, und die Stichiren der Propheten, 1. Ton (aus dem
Triodion; nach dem Import).

An den Freitagabenden der Großen Fastenzeit (Typikon, Kap. 49) die Große
Komplet ohne Verneigungen: nach dem ersten Trisagion «Апостоли, мученицы»,
«Помяни, Господи», «Мати святая»; nach dem zweiten «Помилуй нас, Господи»; der
Kanon für die Entschlafenen des Tons (der zweite Samstagskanon des Oktoechos,
mit «Покой, Господи»), danach der Kanon des Heiligen des Menaions am
kommenden Sonntag, wenn er kein Zeichen hat und kein Fest in diese Tage fällt
(«последование минеи, прилучающихся святых в субботы и недели… тако творим во
всех пятках в вечер»); «Достойно есть», nach dem Trisagion das Kondakion «Со
святыми упокой», die kleine Entlassung. Am Freitag der 1. Woche Troparion
«Велия веры», «Вся паче смысла» und Kondakion «Веру Христову» des hl.
Theodor. Am Freitag der 5. Woche die kleine Komplet mit dem Kanon für die
Entschlafenen; mit dem Vorfest der Verkündigung am Akathistos-Samstag mit
dessen Vieroden-Kanones. Am Freitag der 6. Woche die Große Komplet mit dem
Troparion «Общее воскресение», dem Kanon des Triodions vom hl. Andreas von
Kreta, 1. Ton (nach dem Import), dem Irmos «Сотвори державу» statt «Достойно»
und dem Kondakion des Festes.

Am Samstagabend vor dem 1. bis 5. Sonntag und vor dem Palmsonntag keine
Komplet: es wird die Vigil gefeiert. Die Komplet «аще же несть бдения» gibt das
Typikon nur für die vorbereitenden Sonntage.

In der Karwoche (Typikon, Kap. 49) wird am Sonntag-, Montag-, Dienstag- und
Mittwochabend die Dreiode des hl. Andreas von Kreta des folgenden Tages
gesungen (aus dem Triodion, nach dem Import): der Irmos zweimal, die
Troparien mit dem Kehrvers «Слава Тебе, Боже наш, слава Тебе», das Sedalen
nach der ersten Ode, am Ende jeder Ode der Irmos von beiden Chören; nach dem
Trisagion das Kondakion des Triodions. Am Sonntagabend die Kleine Komplet mit
den Fastenverneigungen, Kondakion «Иаков рыдаше». Am Montag- und Dienstagabend
die Große Komplet mit den Verneigungen und den gewöhnlichen Troparien, statt
«Достойно» der Irmos der 9. Ode und eine Verneigung bis zur Erde, nach dem
Trisagion das Kondakion des Tages und «Господи сил» wie gewöhnlich. Am
Mittwochabend die Kleine Komplet ohne Verneigungen (sie hören in der Kirche
nach der Liturgie der Vorgeweihten Gaben auf), Kondakion «Хлеб прием», nach
der Entlassung drei Verneigungen «вси равно косно». Die Komplet am Abend des
Großen Freitags steht unter dem Datum des Großen Samstags: die Komplet gehört
immer zum folgenden Tag. Am Donnerstagabend (Datum: Großer Freitag) die Kleine
Komplet mit der Dreiode des Großen Freitags (8. Ton, Oden 5, 8, 9: «Мрак души
моея»), Kondakion «Нас ради распятаго», Entlassung «Иже за превосходящую
благость».

Die Kanones des Menaions in den Komplets der Fastenzeit (Typikon, Kap. 49;
verteilt wie in den Богослужебные указания 2026) werden nach dem Kanon der
Gottesmutter gelesen, am Sonntagabend nach dem Glaubensbekenntnis. Ab
Montagabend der 2. Woche die Gottesdienste der Heiligen von Lazarus-Samstag
bis Thomassonntag, ein Tag pro Abend der Reihe nach («поются в повечериих
каноны минеи, имущих прилучитися святых, от субботы лазаревы до недели
фомины»). Diese Abende haben andere Gottesdienste des Menaions:
- 28. Februar im Gemeinjahr: hl. Kassian;
- Dienstag- und Donnerstagabend der 4. Woche: der Heilige des Mittwochs und
  des Freitags (Kanon des Kreuzes im Orthros);
- ab dem Abend des 4. Sonntags: die Heiligen des Donnerstags des Großen
  Kanons (nach dem Triodion), des Akathistos-Samstags und des 5. Sonntags;
- Montag- und Dienstagabend der 6. Woche: Vorfest und Abschluss der
  Verkündigung mit dem Erzengel, wenn sie in die Karwoche oder die Lichte
  Woche fallen («в мимошедших днех шестыя недели»).

Am Mittwochabend der 5. Woche die Kleine Komplet in den Zellen ohne
Verneigungen und Kanones, nach dem Trisagion das Kondakion «Душе моя».
Heilige dieser Tage mit Zeichen werden nicht verteilt. Der Heilige des
5. Sonntags wird am Dienstagabend gesungen, da die Komplet am Freitag in den
Zellen ist.

Die Ordnung des Gottesdienstes des Heiligen (BU vom 3. März 2026, nach
Syrnikow): der Kanon an die Gottesgebärerin aus dem Oktoechos und der Kanon
des Heiligen, ohne Irmen, Ode für Ode zusammen, mit den Bittkehrversen
«Пресвятая Богородице, спаси нас» und an den Heiligen («Преподобне отче
Кассиане, моли Бога о нас»); «Ehre» das letzte Troparion des Heiligen, «Auch
jetzt» das Theotokion. Nach der 3. Ode das Sedalion des Heiligen und sein
Theotokion (Kreuz-Theotokion für Mittwoch und Freitag); hat der Heilige ein
Kondakion, dort «Ehre, auch jetzt» das Sedalion der Gottesgebärerin und nach
der 6. Ode Kondakion und Ikos, sonst nach der 6. Ode das Sedalion der
Gottesgebärerin. Nach der 9. Ode die Stichiren des Heiligen zu «Herr, ich
rufe» mit dem Kehrvers, «Ehre» das Doxastikon oder die letzte Stichira,
«Auch jetzt» das Theotokion (Kreuz-Theotokion für Mittwoch und Freitag);
dann «Würdig ist es». Am Sonntag- und Freitagabend wird der Kanon des
Heiligen allein in derselben Ordnung gelesen. Der Kehrvers wird beim Import
aus dem Titel des Gottesdienstes gebildet (`me.MM.DD.compline.refrain`): der
Rang im Vokativ, der Name wie in den Hymnen des Tages oder nach seiner
Endung, «(имярек)», wenn er nicht gefunden wird.

Polyeleos am Montag: am Sonntagabend die Kleine Komplet ohne Kanon an die
Gottesgebärerin, mit dem dorthin verlegten Heiligen, nach dem Trisagion das
Kondakion des Heiligen (BU vom 9. März 2026). Vor einem Fest oder einem
Heiligen mit Litija (auch der Verkündigung an einem Sonntag oder Montag)
keine Komplet: am Vorabend die Vigil. Das Vorfest am Samstag der 3. oder
4. Woche: am Freitagabend die Große Komplet ohne Verneigungen, das Troparion
des Vorfests statt «Просвети очи», der Kanon für die Entschlafenen aus dem
Oktoechos, nach «Würdig ist es» das Kondakion des Vorfests (Kap. 48). Der
Abschluss der Verkündigung am Montag: am Sonntagabend «канон рядовый минеи»
des 26. März.

Verkündigung am Großen Freitag: am Donnerstagabend Kleine Komplet mit dem
Dreioden-Kanon des Großen Freitags, nach dem Trisagion das Kontakion des
Tages, «Ehre, auch jetzt» das Kontakion des Festes. Verkündigung am Großen
Samstag: am Freitagabend die Komplet «in den Zellen» mit dem Kanon von der
Klage der Gottesgebärerin, nach dem Trisagion das Kontakion des Tages,
«Ehre, auch jetzt» das Kontakion des Festes (Kap. 48).

¹⁵ Orthros der Geburt Christi und der Theophanie — nach dem Menaion, in der Ordnung des festlichen
Orthros: «Бог Господь» und Troparion des Festes dreimal (an der Theophanie das eigene, nicht
das erste im Menaion: davor stehen die Troparien der Königlichen Stunden), zwei Kathismen mit
Sedalien (ein drittes gibt es nicht), Polyeleos und Sedalion danach, Anabathmoi, Prokimenon,
Evangelium, nach Psalm 50 bei «Слава… И ныне…» — «Всяческая днесь…» statt
«Молитвами апостол / Богородицы» und Stichire, zwei Kanones mit Katavasia (beide
Hirmen), Hypakoë nach der 3. Ode, Kondakion und Ikos nach der 6., 9. Ode mit den
Kehrversen des Hirmologions, Exapostilarion dreimal, Lobstichiren, Große Doxologie. Die Zerlegung
der Kanones des Menaions wurde korrigiert: Die Hypakoë wird als Sedalion nach der 3. Ode genommen, Kehrverse und
Rubriken der 9. Ode geraten nicht mehr unter die Troparien (das korrigierte auch 06.29,
08.15, 09.14, 01.01), die 7. Ode der Geburt Christi ohne Überschrift nach dem Ikos.
Am Sonntag ebenso: «воскресно ничтоже поем» (Typikon, 24. Dezember).
Das Megalynarion mit ausgewähltem Psalm — nach dem Hirmologion («Псалми избраннии» („Ausgewählte Psalmen“)), an allen
Festen, für die es sie gibt (Geburt und Einführung der Gottesgebärerin, Kreuzerhöhung,
Geburt Christi, Theophanie, Begegnung des Herrn, Verkündigung, Geburt und
Enthauptung des Vorläufers, Petrus und Paulus, Verklärung, Entschlafen der Gottesgebärerin): Der Klerus
singt das Megalynarion, der Chor wiederholt es, nach jedem Psalmvers — das Megalynarion, «Слава, и
ныне: Аллилуиа» dreimal. Heilige mit Zeichen, für die das Menaion kein Megalynarion hat,
erhalten das allgemeine Megalynarion des Hirmologions nach ihrem Rang (Mönchsheiliger, Hierarch, Märtyrer,
Apostel, Körperlose Mächte) mit dem Namen des Heiligen anstelle von «имярек» („N.“) im Vokativ
(«святителю отче Николае») und den Versen des allgemeinen ausgewählten Psalms; der Rang ist derselbe
wie für das Allgemeine Menaion, der Name stammt aus der Überschrift des Tages. Wo es mehrere Heilige gibt («отец
наших», «мучеников»), bei heiligen Frauen, bei einem Fürsten ohne anderen Rang oder wenn der Name nicht gefunden wird, —
wird kein Megalynarion eingesetzt. Ein eigenes Megalynarion des Menaions erhält bei Heiligen die Verse
des allgemeinen Psalms nach dem Rang, bei Ikonen der Gottesgebärerin die des ausgewählten Psalms der Geburt der
Gottesgebärerin.

Nicht fertig: genaue Verteilung der Kehrverse der 9. Ode auf die Troparien
des zweiten Kanons.

¹⁶ Liturgie der Vorbereitungswochen — nach dem Fasten-Triodion (orthlib,
`tp.<tag>.*`). Sonntage des Zöllners und Pharisäers, des verlorenen Sohnes, des Fleischverzichts, des Käseverzichts:
Typika-Antiphonen, Seligpreisungen des Tons auf 6 und die 6. Ode des Triodions auf 4 (mit ihrem «Слава» und
Theotokion); Troparion und Kondakion der Auferstehung (und der Kirche), «Слава» Kondakion des Triodions,
«И ныне» «Предстательство»; der Heilige des Menaions wird an den Sonntagen des Zöllners und des verlorenen Sohnes nicht
gesungen («поем в пяток на повечерии» („wir singen ihn am Freitag in der Komplet“)), am Sonntag des Käseverzichts — wird er gesungen; Prokimenon und
Alleluja des Tons, an den Sonntagen des Fleisch- und des Käseverzichts — eigene («Велий Господь наш»,
«Помолитеся»); Apostel und Evangelium des Sonntags (nach dem Lektionar — des Triodions);
«Хвалите Господа». Gedenksamstag der Verstorbenen vor dem Sonntag des Fleischverzichts: Seligpreisungen auf 8 aus der 3. und
6. Ode des Triodion-Kanons; «Глубиною мудрости», «Слава» «Со святыми упокой»,
«И ныне» «Тебе и стену»; Prokimenon «Души их во благих водворятся», Apostel und
Evangelium des Tages und für die Verstorbenen (1 Thess, Perikope 270; Joh, Perikope 16), Alleluja «Блажени,
яже избрал», Kommunionvers «Блажени, яже избрал». Samstag der Käsewoche (der ehrwürdigen
Väter): Seligpreisungen auf 8 aus der 3. und 6. Ode; «Боже отец наших», «Слава» Kondakion;
Prokimenon «Восхвалятся преподобнии», Lesungen des Tages und der ehrwürdigen Väter (Gal, Perikope 213;
Mt, Perikope 43), Alleluja «Насаждени в дому Господни», Kommunionvers «Радуйтеся,
праведнии». Die übrigen Werktage — gewöhnliche Liturgie nach Menaion und Oktoechos mit den Lesungen
der Wochen 34–36 des Lektionars; am Mittwoch und Freitag der Käsewoche keine Liturgie (sofern
kein Fest). Die Begegnung des Herrn in diesen Wochen — festliche Liturgie. Ihre Nachfeier wird
nach dem Typikon (2. Februar) verkürzt: der Abschluss wird verlegt — vom Sonntag des verlorenen
Sohnes, Montag oder Dienstag der Fleischwoche auf deren Freitag; von Mittwoch–Samstag auf den
Dienstag der Käsewoche; vom Sonntag des Fleischverzichts und Montag auf den Donnerstag der
Käsewoche; von Dienstag und Mittwoch auf den Samstag der Käsewoche; von Donnerstag–Samstag auf den
Sonntag des Käseverzichts; fällt das Fest auf diesen Sonntag, wird es nur einen Tag gefeiert (den
Samstag vor dem Sonntag des verlorenen Sohnes nennt das Typikon nicht: Abschluss am Freitag, wie
vom Sonntag des verlorenen Sohnes). Am Fleischsamstag entfällt die Nachfeier. Sonntag der
Nachfeier: Seligpreisungen des Tons auf 4, 6. Ode des Triodions auf 4, Ode des Tages des Festes auf
4; Auferstehungstroparion und des Festes, «Слава» Kondakion des Triodions, «И ныне» des Festes;
Prokimenon, Apostel, Alleluja, Evangelium und Kommunionvers des Tages; an den Horen Kondakien des
Triodions und des Festes im Wechsel. Abschluss am Sonntag: 3. Ode des Triodions, 9. des Festes;
Prokimenon, Apostel, Alleluja, Evangelium und Kommunionvers des Tages und des Festes (das Typikon
bricht bei «прокимен дне, и праздника» ab: das Übrige wie am Fest selbst an einem Sonntag).
Samstag der Käsewoche: Ode des Festes (am Abschluss die 9.) auf 4 und 6. der Väter auf 4; Troparien
des Festes und der Väter (und des Tempels), «Слава» Kondakion der Väter, «И ныне» des Festes;
Prokimenon, Alleluja, Kommunionvers des Festes und der Väter; Lesungen des Tages und der Väter.
Auf einen Werktag verlegter Abschluss: 9. Ode des Festes auf 6; Troparion des Festes, «Слава, и
ныне» sein Kondakion; Prokimenon, Alleluja und Kommunionvers des Festes, Apostel und Evangelium des
Tages; an den Horen nur das Fest. Die übrigen Werktage — gewöhnliche Liturgie der Nachfeier. Vesper
und Orthros an diesen Tagen: nicht fertig (wie die übrigen Tage des Triodions).

¹⁷ Samstage und Sonntage der Großen Fastenzeit — nach dem Fasten-Triodion (`tp.<tag>.*`) und dem
Typikon (Kap. 49): 1. Samstag (hl. Großmärtyrer Theodor Tiron), 2.–4. (Gedenksamstage der Verstorbenen),
5. (Akathistos-Samstag, Lobpreis der Gottesgebärerin), Sonntage 1–5. Liturgie: an den Sonntagen — des hl. Basilius
des Großen; Seligpreisungen des Tons und, wo das Triodion es vorschreibt, eine Ode des Tageskanons (1. Sonntag —
6. Ode, Sonntag der Kreuzverehrung — 3. Ode des Kreuzkanons), an den Samstagen — 3. und 6. Ode
des Kanons des Heiligen (Theodor, Akathistos); Troparion der Auferstehung, der Kirche und des Tages
(«Пречистому образу», des hl. Gregor Palamas, «Спаси, Господи», des hl. Johannes
Klimakos, der hl. Maria von Ägypten), Kondakion der Auferstehung, «Слава» Kondakion
des Triodions, «И ныне» «Предстательство»; am Sonntag der Kreuzverehrung statt des Trishagion
«Кресту Твоему», Kommunionvers «Знаменася»; Prokimena, Alleluja und Kommunionverse nach der
Ordnung des Triodions (1. Sonntag — «Благословен еси, Господи Боже отец наших»,
3. — «Спаси, Господи, люди Твоя», 4. — des Tons und «Восхвалятся преподобнии»;
am 2. — «вся служба стительская» („der ganze Gottesdienst für einen Hierarchen“): Prokimenon, Lesungen, Alleluja und Kommunionvers
eines Hierarchen nach dem Allgemeinen Menaion); Lesungen des Tages nach dem Lektionar und zweite Lesungen — des Heiligen,
der Verstorbenen, der Gottesgebärerin (nach den Perikopen der Ordnung). Gedenksamstage der Verstorbenen: «Апостоли,
мученицы», «Помяни, Господи», «Слава» «Со святыми упокой», «И ныне» «Тебе и
стену»; Prokimenon, Alleluja und Kommunionvers des Tages und für die Verstorbenen. Stunden (auch an den Sonntagen und
Samstagen der Vorbereitungswochen): Troparion der Auferstehung, «Слава» Troparion des Tages,
Kondakion des Triodions; an Samstagen — Troparion und Kondakion des Tages, an Gedenksamstagen — für die
Verstorbenen. Vesper der Sonntage (am Samstagabend, Vigil): «Господи, воззвах» auf
10 — aus dem Oktoechos (Auferstehungsstichiren und die des Anatolios) und aus dem Triodion (4; am 2. — des Hierarchen auf 4,
am 4. und 5. — der Heiligen auf 3), «Слава» des Triodions, «И ныне» Dogmatikon des Tons;
Prokimenon «Господь воцарися» („Der Herr ist König“); Aposticha des Oktoechos, «Слава» des Triodions, «И ныне»
Theotokion in dessen Ton (am Sonntag der Kreuzverehrung «Слава, и ныне» des Triodions);
«Богородице Дево» („Gottesgebärerin, Jungfrau“) zweimal und Troparion des Tages (am 2. — dreimal); der Heilige des Menaions — in der
Komplet. Troparion des hl. Johannes Klimakos — nach dem Triodion: «Пустынный житель».
Orthros der Sonntage — sonntäglich nach dem Oktoechos, mit dem Triodion statt des Menaions: «Бог
Господь» — Troparion der Auferstehung zweimal, «Слава» Troparion des Tages, «И ныне»
Theotokion in dessen Ton; «Непорочны» statt des Polyeleos; nach Psalm 50
«Покаяния отверзи ми двери», «На спасения стези», «Помилуй мя, Боже»,
«Множества содеянных»; Kanon der Auferstehung auf 4, der Gottesgebärerin auf 2 und des Triodions auf
8 (am 1. Sonntag — Auferstehung 4, Kreuz-und-Auferstehung 2, Gottesgebärerin 2, Triodion 6);
Katavasia des Triodions am 1. Sonntag und am Sonntag der Kreuzverehrung, sonst «Отверзу уста моя»; nach der 3.
Ode Sedalion des Triodions (am 2. — mit dem Kondakion «Ныне время делательное», am 4. und
5. — mit Kondakion und Ikos des Heiligen), nach der 6. — Kondakion und Ikos des Triodions (1.,
3.), des Hierarchen (2.) oder der Auferstehung; Exapostilarion des Morgenevangeliums, «Слава» des Triodions,
«И ныне» dessen Theotokion; Lobstichiren des Oktoechos auf 4 und des Triodions auf 4, «Слава»
Idiomelon des Triodions («паки тойже», 1. und 3.) oder die Evangelienstichire.
Orthros des 1. Samstags (hl. Großmärtyrer Theodor Tiron) — samstäglich mit «Бог Господь», Triodion
statt Menaion: «Велия веры» zweimal, «Вся паче смысла»; Kathismen 16 und 17, nach dem
16. Märtyrer-Sedalion des Oktoechos, nach dem 17. — Sedalien des Heiligen; Kanon der Kirche
(der Gottesgebärerin) auf 6 und des Heiligen auf 8, Katavasia «Отверзу уста моя»; nach der 3. Ode
Sedalion des Heiligen, nach der 6. sein Kondakion und Ikos; Exapostilarion des Heiligen und Theotokion;
Lobstichiren des Heiligen auf 4, «Слава», «И ныне»; Aposticha des Heiligen mit den Versen
«Праведник яко финикс», «Насаждени в дому Господни», «И ныне» «Владычице,
приими молитвы» (im Triodion mit Anfangsworten, der Text — nach dem Allgemeinen Menaion).
Orthros der Gedenksamstage (Samstag vor dem Fleischverzicht, 2., 3. und 4.
Samstag der Fastenzeit; nicht wenn die Auffindung des Hauptes des
Vorläufers, die Vierzig Märtyrer oder die Verkündigung auf sie fallen):
«Аллилуиа» für die Entschlafenen (vor dem Fleischverzicht im 8. Ton, in der
Fastenzeit im 2.) mit «Блажени, яже избрал», «И память их», «Души их»;
Troparien «Глубиною мудрости» zweimal und «Тебе и стену» bzw. «Апостоли,
мученицы» zweimal, «Помяни, Господи», «Мати святая»; 16. Kathisma mit den
Sedalien des Oktoechos (Märtyrer und Entschlafene); «Непорочны» in zwei
Stasen mit dem Kehrvers «Благословен еси, Господи», dazwischen die Ektenie
für die Entschlafenen; Troparien «Святых лик», «Аллилуиа» dreimal, Ektenie
mit dem Gebet «Боже духов» (nach dem Hieratikon eingegeben,
`data/texts/parish.yaml`), Sedalion «Покой, Спасе наш», «От Девы
возсиявый»; Kanon: vor dem Fleischverzicht der der Kirche (Gottesgebärerin)
auf 6 und der des Triodions auf 8 mit der 2. Ode und der Katavasia des
Triodions; in der Fastenzeit der des Menaions mit seinem Hirmos auf 6 und
der der Kirche auf 4, ab der 6. Ode der Vieroden-Kanon des Triodions; nach
der 6. Ode «Со святыми упокой» und der Ikos «Сам един еси»; Exapostilarien
für die Entschlafenen; Lobpsalmen mit Stichiren auf 4 (des Triodions bzw.
der Märtyrer des Oktoechos), «Слава» für die Entschlafenen; die Doxologie
gelesen; Aposticha des Oktoechos (des Theophanes für die Entschlafenen),
vor dem Fleischverzicht «Слава» des Damaskenos und Theotokion des Triodions;
«Благо есть», Troparien, inständige Ektenie.
Orthros des Akathistos-Samstags (5. Samstag der Fastenzeit; nicht am Fest
der Verkündigung): «Бог Господь» im 8. Ton, Troparion «Повеленное тайно»
dreimal; 16. Kathisma, kleine Ektenie, erste Stasis des Akathistos
(«Взбранной Воеводе», Ikoi 1–3 mit ihren Kondakia, «Взбранной Воеводе»);
17. Kathisma, zweite Stasis; Psalm 50 und Kanon: Oden 1–5 der der Kirche
(der Gottesgebärerin aus dem sonntäglichen Oktoechos) mit Hirmos und der
des Akathistos «Радости приятелище», Oden 6–9 der des Akathistos mit Hirmos
und die Triodien des Triodions, Katavasia «Отверзу уста моя»; nach der 3.
Ode die dritte Stasis und das Sedalion «Великий воин», nach der 6. die
vierte (13. Kondakion dreimal, erster Ikos noch einmal, «Взбранной
Воеводе»); Exapostilarion «Еже от века»; Lobpsalmen auf 4, «Слава, и ныне»
«Языка, егоже не ведяше»; große Doxologie, Troparion, Ektenien. Die Rede
auf den Akathistos und das Synaxarion werden nicht gelesen.

Orthros des Lazarus-Samstags (Triodion, Typikon Kap. 49): «Бог Господь», Troparion «Общее
воскресение» dreimal; Kathisma 16, kleine Ektenie, Sedalion «Ущедрив Марфины и Мариины слезы»,
«Слава, и ныне» dasselbe; Kathisma 17 mit den Auferstehungstroparien «Ангельский собор», kleine
Ektenie, Sedalion «Источник премудрости», «Слава, и ныне» dasselbe; «Воскресение Христово видевше»,
Psalm 50; Kanon: Oden 1, 3–5 die zwei Kanones des Triodions, Oden 6–9 beide Dreioden-Kanones
(Irmos zweimal), Katavasia «Воду прошед»; «Честнейшую» wird nicht gesungen; nach der 3. Ode
Sedalion «Вкупе предстасте», «Слава, и ныне» «Проведый вся»; nach der 6. Kondakion «Всех радость
Христос» und Ikos; «Свят Господь Бог наш»; Exapostilarion «Словом Твоим» zweimal, «Слава, и ныне»
«Лазарем Тя Христос»; Lobpsalmen auf 8 mit den Versen des Triodions bei den letzten zwei, «Слава»
«Велие и преславное чудо», «И ныне» «Преблагословенна еси»; große Doxologie, Troparion, Ektenien,
Entlassung. Die Auslegung des Johannesevangeliums und das Synaxarion werden nicht gelesen; nach
Psalm 50 folgt gleich der Kanon (Typikon: «и прочая по обычаю»).

Lazarus-Samstag (Triodion, Typikon Kap. 49): typische Antiphonen; Seligpreisungen auf 8 — 3. Ode
des ersten Kanons (4) und 6. Ode beider Kanones (2 + 2), «Слава» und «И ныне» Doxastikon und
Theotokion der 3. Ode des zweiten Kanons (die 6. hat keine; unsere Anordnung — das Triodion sagt nur
«песнь 3-я и 6, на 8»); Einzugsvers des Sonntags («воскресый из мертвых»; von Triodion und Typikon
nicht genannt); Troparion «Общее воскресение», «Слава, и ныне» Kondakion «Всех радость Христос»;
«Елицы во Христа» statt des Trisagions; Prokimenon «Господь просвещение мое», Apostel (Hebr
12,28–13,8), Alleluja «Господь воцарися», Evangelium (Joh 11,1–45), «Достойно есть», Kommunionvers
«Из уст младенец»; gewöhnliche Entlassung. An den Horen Troparion und Kondakion des Tages.

Palmsonntag (Triodion, Typikon Kap. 49): nur der Gottesdienst des Festes, ohne den sonntäglichen
Oktoechos. Vesper: «Блажен муж» — das ganze Kathisma; «Господи, воззвах» auf 10 — die fünf
Idiomela des Triodions, jedes zweimal, «Слава, и ныне» das erste («Днесь благодать Святаго Духа»);
Einzug, «Господь воцарися»; drei Lesungen (Gen 49, Zef 3, Sach 9); Litija mit den Idiomela des
Triodions, «Слава, и ныне» «Прежде шести дней»; Aposticha mit den Versen «Из уст младенец» und
«Господи Господь наш», «Слава, и ныне» «Днесь благодать»; «Общее воскресение» zweimal, «Спогребшеся»
einmal; Brotsegnung. Orthros: «Бог Господь», «Общее воскресение» zweimal, «Слава, и ныне»
«Спогребшеся»; Kathismen 2 und 3 mit den Sedalien des Triodions (bei «Слава, и ныне» ein weiteres);
Polyeleos (ohne «Непорочны») und Sedalion; erste Antiphon des 4. Tons, Prokimenon «Из уст
младенец», Evangelium (Mt 21,1–11.15–17); «Воскресение Христово видевше» entfällt, «но абие
псалом 50»; Gebet zur Segnung der Palmzweige; «Слава, и ныне» «Днесь Христос входит», «Помилуй
мя, Боже», «Днесь благодать»; Kanon des hl. Kosmas «Явишася источницы» (Oden 1, 3–9), Irmos
zweimal, Katavasia der Irmos «оба лика»; nach der 3. Ode Hypakoi «С ветвьми воспевше», nach der 6.
Kondakion und Ikos; «Честнейшую» wird nicht gesungen; kein Exapostilarion — «Свят Господь Бог наш»;
Lobpsalmen auf 6 (die ersten zwei Stichiren zweimal — unsere Lesart von «повторяюще два»), «Слава,
и ныне» «Прежде шести дней»; große Doxologie, «Общее воскресение». Liturgie des hl. Johannes
Chrysostomus mit den Festantiphonen (Ps 114, 115, 117), Einzugsvers «Благословен грядый во имя
Господне», Troparien «Общее воскресение», «Слава» «Спогребшеся», «И ныне» Kondakion «На престоле
на небеси»; Prokimenon «Благословен грядый», Apostel (Phil 4,4–9), Alleluja «Воспойте Господеви
песнь нову», Evangelium (Joh 12,1–18), statt «Достойно есть» der Irmos der 9. Ode «Бог Господь, и
явися нам», Kommunionvers «Благословен грядый». An den Horen «Общее воскресение», «Слава»
«Спогребшеся», Kondakion «На престоле». Die Troparien des Kanons werden nicht bis auf 12
wiederholt; die Lesungen (Homilien, Synaxarion) entfallen; kein Megalynarion (weder Triodion noch
Typikon geben eines).

Der Orthros enthält beide Kanones des hl. Theodor. Am zweiten Sonntag
folgen auf fünf Auferstehungsstichiren drei Stichiren des hl. Gregor Palamas
und das Idiomelon mit Vers und Wiederholung bei Ehre. An den Gedenksamstagen
erklingen die Troparien des Oktoechos zu den Seligpreisungen. Für alle sechs
Samstage einschließlich des Lazarus-Samstags liefert `-service vespers` die
Freitagsvesper mit den Lesungen und der Liturgie der Vorgeweihten Gaben.
Bei Mariä Verkündigung am Samstag folgen fünf Festlesungen und nach der
Liturgie das Große Apodeipnon mit Litia. Am Sonntag beginnt die Vigil mit
der Großen Vesper. Der Orthros verbindet Fest und Triodion.

¹⁸ Orthros an den Werktagen der Großen Fastenzeit (Montag bis Freitag der sechs Wochen) — mit
«Аллилуиа» nach dem Typikon (Kap. 49, «сице да бывает утреня … во всю святую
четыредесятницу») und dem Horologion: statt «Бог Господь» — «Аллилуиа» im Ton der
Woche mit den Versen «От нощи утренюет дух мой» („Von der Nacht an wacht mein Geist zu Dir“) und den Trinitätshymnen (Triadika) des Tons (der erste mit
dem Tagesschluss: «предстательствы безплотных Твоих», «молитвами Предтечи
Твоего», «силою Креста Твоего», «молитвами апостол Твоих и святителя
Николая»); drei Kathismen nach der Psalterordnung für die heilige Vierzigtägige Fastenzeit (Kap.
17; in der 5. Woche eine eigene Ordnung); nach dem 1. — Sedalien des Oktoechos, nach dem 2. und 3. —
des Triodions (des Joseph und des Theodor), «Слава, тойже»; Kanon des Menaions mit den Triodia (Dreioden-Kanons) des Triodions
(`tp.w<woche>_<tag>.*`, der Oktoechos wird nicht gesungen), mit -typikon — mit den biblischen Oden
der Fastenzeit auf 14; nach der 3. Ode Sedalion des Heiligen, nach der 6. sein Kondakion und
Ikos; Katavasia — Hirmos des letzten Triodions, in der 3. und 6. Ode ohne
Triodion — Hirmos des Menaions nur nach der Ode; «Слава Тебе, Боже наш, слава Тебе»
und «Благословим Отца» — wie im Triodion; nach der 9. — «Достойно есть», das Trinitäts-Exapostilarion
(Photagogikon) des Tons dreimal mit dem Tagesschluss; Lobpsalmen und Doxologie werden gelesen; bei den
Aposticha Idiomelon des Triodions zweimal, Martyrikon, Theotokion (am Freitag der 6.
Woche «Слава» Idiomelon «Душеполезную совершивше», «И ныне» dasselbe);
«Благо есть», «В храме стояще», «Господи, помилуй» 40-mal, «Сый благословен»,
«Царю Небесный» („Himmlischer König“), Gebet des hl. Ephräm — und die Erste Stunde.

Am Donnerstag der fünften Woche enthält der Orthros Kathisma 8, das Leben
der hl. Maria von Ägypten in zwei Lesungen, den Großen Kanon, die Triodien,
das Synaxarion des Triodions und die Seligpreisungen. Das Extraktionsskript
benötigt auch `hiptexts/zhitia/01mar.rar`. Die Verlegung bei Verkündigung
und das Synaxarion des Menaions fehlen noch.

Nicht fertig: Märtyrer-Sedalion nach der 6. Ode, wenn der Heilige kein
Kondakion hat; Sedalien und Lesungen zu den Kathismen; Metanien.

Mittwoch und Freitag der Kreuzwoche (Triodion, Богослужебные указания
2026): der Kanon des Kreuzes statt des Menaions, mit den Triodien; der
Irmos des Kreuzes außer in der 3. und 6. Ode ohne Triodion; in der 6. Ode ist
der Irmos des Kreuzes die Katavasia. Nach der 3. Ode die Sedalien des
Kreuzes, nach der 6. sein Kondakion und Ikos, am Mittwoch nach der 9. sein
Exapostilarion. In den Horen und den Typika das Kondakion des Kreuzes «Не
ктому пламенное оружие». Die Kreuzverehrung ist nicht enthalten. Für den
Kanon des Kreuzes ist ein neuer Import nötig.

¹⁹ Stunden der Fastenzeit — an den Werktagen der sechs Fastenwochen sowie
am Mittwoch und Freitag der Käsewoche, nach dem Horologion («аще же
аллилуиа…») und dem Triodion (Montag der 1. Woche: «сей образ и чин должен
быти во всю святую четыредесятницу»): nach den Psalmen «Аллилуиа»; das
Kathisma des Tages nach der Psalterordnung (Typikon, Kap. 17; keines zur 1.
Stunde am Montag und Freitag, zur 9. am Freitag und in der Käsewoche); das
Troparion der Stunde dreimal mit seinen Versen («Заутра услыши глас мой»,
«Господи, Иже Пресвятаго Твоего Духа», «Иже в шестый день», «Иже в девятый
час»), «Слава, и ныне» das Theotokion der Stunde; zur 6. Stunde das
Troparion der Prophetie, Prokimenon, Lesung (Jesaja; in der Käsewoche
Joel), Prokimenon nach dem Triodion; statt des Kondakions die Fastentroparien;
«Господи, помилуй» 40, «Иже на всякое время», «Честнейшую», der Ausruf, das
Gebet des hl. Ephräm mit Verneigungen (zur 9. Stunde drei große), das Gebet
der Stunde. Die Werktage der Vorbereitungswochen haben die gewöhnlichen
Stunden nach dem Menaion. Die Begegnung des Herrn an einem Sonntag der
Vorbereitungswochen (Menaion, 2. Februar): Troparion der Auferstehung, «Ehre»
das des Festes, «Jetzt» das Theotokion der Stunde, die Kondakien des Festes
und des Triodions im Wechsel (das des Festes zur 1. und 6. Stunde); fällt die
Begegnung auf den Montag der 1. Woche, wird sie am Käsesonntag gefeiert, und
am Montag sind die Stunden der Fastenzeit. Die Lesungen aus der Leiter werden
nicht gegeben.

Am Großen Montag, Dienstag und Mittwoch erklingt in allen vier Stunden das Kondakion des Tages. Zur dritten und sechsten Stunde werden die Kathismen 7 und 8, 12 und 13 bzw. 19 und 20 gelesen. Die sechste Stunde enthält eine Lesung aus Ezechiel. Die neun Evangelienlesungen zur dritten, sechsten und neunten Stunde reichen von Matthäus bis Joh 13,32. Zur Verkündigung siehe ³².

²⁰ Typika ohne Liturgie nach dem Horologion. An Werktagen ohne Fest und
ohne Heiligen mit Zeichen (auch in den Vorbereitungswochen): Psalmen 102 und
145, «Единородный Сыне», Seligpreisungen, «Помяни нас», «Лик небесный»,
Glaubensbekenntnis, «Ослаби, остави», «Отче наш», Kondakia, «Господи,
помилуй» 12, «Всесвятая Троице», «Буди имя Господне», Psalm 33,
Entlassung. An den Werktagen der Großen Fastenzeit sowie am Mittwoch und
Freitag der Käsewoche die Fastentypika («в великую четыредесятницу не
глаголем изобразительныя псалмы»): Seligpreisungen langsam gesungen mit
«Помяни нас, Господи» zu jedem Vers (in der Käsewoche ohne Gesang
gelesen), «Помяни нас, Господи / Владыко / Святый» mit Verneigungen, …
Kondakia, «Господи, помилуй» 40, «Честнейшую», «Боже, ущедри ны», das
Gebet des hl. Ephräm mit Verneigungen; danach die Vesper. Kondakia: das der
Verklärung, das des Tages (Montag der Engel, Dienstag des Vorläufers,
Mittwoch und Freitag des Kreuzes, Donnerstag der Apostel und des hl.
Nikolaus) und das der Kirche — in einer Kirche des Herrn zuerst das der
Kirche, dann des Tages und des Heiligen; «Слава» «Со святыми упокой», «И
ныне» «Предстательство» (Kirche der Gottesgebärerin: deren Kondakion;
Samstag: das der Märtyrer «Яко начатки»).

Am Großen Montag, Dienstag und Mittwoch erklingt in den Typika das Kondakion
des Tages, danach gegebenenfalls das des Kirchenheiligen. In einer Kirche der
Gottesmutter folgt ihr Kondakion auf „Jetzt und immerdar“. Am Mittwoch treten
das Gebet „Allbarmherziger Gebieter“ und der Ritus der Vergebung an die Stelle
der üblichen Entlassung.

An diesen drei Tagen liefern `vespers` und `liturgy` für das jeweilige Datum die
Vesper mit der Liturgie der vorgeweihten Gaben. Auf das 18. Kathisma, zehn
Stichiren, den Einzug mit dem Evangelium und die Lesungen aus Exodus und Ijob
folgen „Mein Gebet steige auf“ und Mt 24,3–35, 24,36–26,2 bzw. 26,6–16.
Eine separate Vesper fehlt noch. Zur Verkündigung siehe ³².

Die Typika an Sonntagen, Festen, in der Nachfeier und bei Heiligen mit Zeichen fehlen noch.

²⁴ Großer Donnerstag (Triodion, Typikon, Kap. 49). Orthros: Beginn wie am
Donnerstag der 5. Woche, «Аллилуиа» im 8. Ton, das Troparion «Егда славнии
ученицы» dreimal; keine Kathismen; das Evangelium (Lk 22,1–39), Psalm 50
ohne «Спаси, Боже, люди Твоя»; der Kanon des hl. Kosmas (Oden 1, 3–9), der
Irmos zweimal, die Katavasia der Irmos; nach der 3. Ode das Sedalion im 1.
Ton, «Слава» im 3., «И ныне» im 4.; nach der 6. das Kontakion «Хлеб прием»
und der Ikos; das Magnificat; das Exapostilarion «Чертог Твой» dreimal; die
Lobpsalmen gelesen, die Idiomela auf 4, «Слава, и ныне» «Егоже проповеда»;
die Doxologie gelesen; die Aposticha mit ihren Versen, «Слава» «Нрав твой
льсти», «И ныне» «Тайноводствуя»; «Благо есть», das Trishagion, das
Troparion, die inständige Ektenie; die 1. Stunde schließt sich an. Keine
Verneigungen (kein Gebet des hl. Ephräm). Die 1. Stunde: das Troparion, «И
ныне» «Что Тя наречем»; das Troparion der Prophetie «Заушенный», ein
Prokimenon, die Lesung (Jer 11,18–12,15), ein Prokimenon; das Kontakion
«Хлеб прием». Die 3., 6. und 9. Stunde «просто», mit Troparion und
Kontakion des Tages. Die Typika: die Seligpreisungen gelesen, «Помяни нас»,
«Лик небесный», das Credo, «Ослаби», das Vaterunser, das Kontakion,
«Господи, помилуй» 40, «Всесвятая Троице», die Entlassung. Die Vesper ist
mit der Liturgie des hl. Basilius verbunden (-service liturgy): «Господи,
воззвах» auf 10 — fünf Idiomela, jedes zweimal, «Слава, и ныне» «Рождение
ехидново»; der Einzug mit dem Evangelium, das Prokimenon «Изми мя», drei
Lesungen (Ex 19,10–19, Ijob 38,1–23; 42,1–5, Jes 50,4–11) mit einem
Prokimenon nach der ersten; die kleine Ektenie, das Trishagion; das
Prokimenon «Князи людстии», der Apostel (1 Kor 11,23–32), das Alleluja mit
drei Versen, das zusammengesetzte Evangelium (Mt 26,1–20, Joh 13,3–17, Mt
26,21–39, Lk 22,43–45, Mt 26,40–27,2); statt des Cherubimhymnus «Вечери
Твоея тайныя» — zweimal vor dem Großen Einzug, das dritte Mal danach mit
dreimal «аллилуиа»; als Zadostojnik der Irmos «Странствия Владычня»;
«Вечери Твоея тайныя» mit «аллилуиа» statt des Kinonikons und statt «Да
исполнятся»; die Entlassung «Иже за превосходящую благость» (Hieratikon).
Die Fußwaschung ist nicht enthalten; die Lesungen (Homilien, Synaxarion)
entfallen.

²⁵ Großer Freitag (Triodion, Typikon, Kap. 49). Orthros der heiligen
Leiden (Zwölf Evangelien; am Donnerstagabend gesungen): Beginn wie am
Donnerstag der 5. Woche, «Аллилуиа» im 8. Ton, das Troparion «Егда славнии ученицы», «Слава» und «И ныне» dasselbe; kleine Litanei und 1. Evangelium (Joh 13,31–18,1).
Fünfzehn Antiphonen, jedes Troparion zweimal, «Слава» das Theotokion, «И
ныне» dasselbe; nach je drei die kleine Litanei mit eigenem Ausruf (Богослужебные
указания), das Kathisma-Troparion («Слава» und «И ныне» dasselbe) und ein
Evangelium (2.–6.); die Seligpreisungen mit Troparien (4. Ton), kleine
Litanei, das
Prokimenon «Разделиша ризы Моя», 7. Evangelium, Psalm 50, 8. Evangelium;
der Dreioden-Kanon des hl. Kosmas (Oden 5, 8, 9; Hirmos zweimal, Troparien mit dem Kehrvers «Слава Тебе,
Боже наш, слава Тебе», Katavasia der Hirmos; kein Magnificat), nach der 5.
Ode Litanei, Kondakion «Нас ради Распятаго» und Ikos, nach der 9. Litanei;
das Exapostilarion «Разбойника благоразумнаго», «Слава» und «И ныне»
dasselbe, 9. Evangelium; die Lobpsalmen, Stichiren auf 4 (die erste
zweimal), «Слава», «И ныне», 10. Evangelium; «Слава Тебе, показавшему нам свет» und Doxologie gelesen (ohne «Тебе
слава подобает»),
Bittlitanei, 11. Evangelium; die Apostichen, 12. Evangelium; «Благо есть»,
Trisagion, Troparion «Искупил ны еси», inständige Litanei, Entlassung «Иже
оплевания, и биения» (Hieratikon). Vor jedem Evangelium «И о сподобитися
нам» und nach dem Brauch «Слава страстем Твоим, Господи», danach «Слава
долготерпению Твоему, Господи». Königliche Stunden
(«сказание часов» des Triodions): Psalmen der Stunde, Troparion, «И ныне»
das Theotokion der Stunde; drei Troparien mit Versen, wiederholt;
Prokimenon, Prophetie, Apostel, Evangelium (Mt 27,1–56, Mk 15,1–41, Lk
23,32–49, Joh 18,28–19,37; die Prophetie der 9. Stunde Jer 11,18–12,15 wie
am Großen Donnerstag); Kondakion «Нас ради Распятаго». Typika:
Seligpreisungen gelesen, «Помяни нас», «Лик небесный», Credo, «Ослаби»,
Vaterunser, Kondakion, «Господи, помилуй» 40, «Всесвятая Троице», «Буди имя Господне» dreimal, Psalm 33, «Премудрость», «Достойно есть» bis
«и Матерь Бога нашего», «Пресвятая Богородице, спаси нас», «Честнейшую»,
Entlassung «Иже нас ради человеков… вольное погребение». Keine Liturgie.
Vesper: Psalm 103, große Litanei, kein Kathisma; «Господи, воззвах» auf 6
(die erste Stichire zweimal), «Слава», «И ныне»; Einzug mit dem Evangelium,
Prokimenon, Lesungen (Ex 33,11–23, Prokimenon, Ijob 42,12–17, Jes
52,13–54,1); Prokimenon, Apostel (1 Kor 1,18–2,2), Alleluja, zusammengesetztes
Evangelium (Mt 27,1–38, Lk 23,39–43, Mt 27,39–54, Joh 19,31–37, Mt 27,55–61);
inständige Litanei, «Сподоби, Господи», Bittlitanei; Apostichen; «Ныне
отпущаеши», Trisagion, «Благообразный Иосиф», «Слава, и ныне» «Мироносицам
женам»; Entlassung «Иже нас ради человеков… вольное погребение плотию
изволивый». Die Hinaustragung des Epitaphions während der Troparien steht als
Rubrik (Brauch, nicht im Typikon); das Synaxarion und die Homilien sind nicht
enthalten. Kleine Komplet mit dem Kanon «О распятии Господни и на плач
Пресвятыя Богородицы»: ²⁶.

²⁶ Großer Samstag (Triodion, Typikon, Kap. 49). Kleine Komplet des Großen
Freitags (am Freitagabend): der Kanon «О распятии Господни и на плач
Пресвятыя Богородицы» des Symeon Logothetes (6. Ton; Hirmos zweimal,
Troparien mit dem Refrain «Слава Тебе, Боже наш, слава Тебе», «Слава» und «И
ныне» eigene, Katavasia der Hirmos), nach der 6. Ode Kontakion «Нас ради
Распятаго» und Ikos; statt «Достойно есть» der Hirmos der 9. Ode «Бога
человеком невозможно видети»; nach dem Trisagion das Kontakion. Orthros der
Grablegung (am Freitagabend): Anfang und Hexapsalmos wie üblich, «Бог
Господь», Troparion «Благообразный Иосиф», «Слава» «Егда снизшел еси», «И
ныне» «Мироносицам женам»; Psalm 118 mit den Lobpreisungen in drei Stasen
(jede beginnt und endet mit ihrer ersten Strophe), nach der 1. und 2. kleine
Litaneien mit eigenen Ausrufen; die sonntäglichen Evlogitaria «Ангельский
собор», kleine Litanei, Sedalen «Плащаницею чистою»; Psalm 50; Kanon «Волною
морскою» (Hirmos zweimal, Troparien mit «Слава Тебе, Боже наш, слава Тебе»,
Katavasia der Hirmos; nach der 3. Ode Sedalen «Гроб Твой, Спасе», nach der
6. Kontakion «Бездну заключивый» und Ikos; kein «Честнейшую»); «Свят Господь
Бог наш» dreimal mit seinen Versen (Ps 98,5. 9); Lobpsalmen, Idiomela auf 4,
«Слава» «Днешний день тайно», «И ныне» «Преблагословенна еси»; große
Doxologie gesungen, beim Trisagion die Prozession mit dem Epitaphion
(Rubrik); Troparion «Благообразный» einmal, Troparion der Prophetie
«Содержай концы» (auch zu «Слава, и ныне»), Prokimenon, Ezechiel 37,1–14,
Prokimenon, Apostel (1 Kor 5,6–8, Gal 3,13–14), Alleluja «Да воскреснет
Бог», Evangelium Mt 27,62–66; inständige Litanei und Bittlitanei, Entlassung
«Иже нас ради человеков… вольное погребение»; bei der Verehrung des
Epitaphions «Приидите, ублажим Иосифа». Die 1., 3., 6. und 9. Stunde
«просто», mit Troparion und Kontakion des Tages; Typika wie am Großen
Donnerstag, aber «Господи, помилуй» 12, «Премудрость», «Достойно есть» bis
«и Матерь Бога нашего», «Пресвятая Богородице, спаси нас», «Честнейшую» und
die kleine Entlassung. Mitternachtsgottesdienst wie am Samstag (Kathisma 9),
nach dem 1. Trisagion das Troparion «Благообразный», nach dem 2. das
Kontakion «Бездну заключивый», «Господи, помилуй» 12 und die Entlassung,
ohne «Помяни, Господи». Vesper mit der Liturgie des hl. Basilius: «Господи,
воззвах» auf 8 (vier Auferstehungsstichiren des Oktoichos, 1. Ton, und drei
Idiomela des Triodions, das erste zweimal), «Слава» «Днешний день», «И ныне»
das Dogmatikon «Всемирную славу»; Einzug mit dem Evangelium, kein
Prokimenon; fünfzehn Lesungen, nach der 6. der Gesang des Mose (Lektor «Поим
Господеви», Chor «Славно бо прославися», am Ende singt der Lektor selbst den
Refrain), nach der 15. der Gesang der drei Jünglinge «Господа пойте и
превозносите во вся веки» (den letzten Vers «Хвалим, благословим» singt der
Lektor); «Елицы во Христа» statt des Trisagions; Prokimenon «Вся земля»,
Apostel (Röm 6,3–11), «Воскресни, Боже» mit seinen Versen statt des
Alleluja, Evangelium (Mt 28,1–20); «Да молчит всякая плоть» statt des
Cherubimhymnus (vor dem Großen Einzug bis «в снедь верным», danach ab
«Предходят же Сему»), «Не рыдай Мене, Мати» statt «Достойно», Kinonikon
«Воста, яко спя, Господь». Nicht enthalten: Synaxarion, Homilien, die
Segnung von Broten und Wein, das Gebet um Frieden im Heiligen Land. Die
Ordnung ist mit den Богослужебные указания abgeglichen; die Entlassung der
Liturgie ist die übliche, ohne «Воскресый из мертвых».

²⁷ Die Werktagsvesper der Großen Fastenzeit und die Liturgie der
vorgeweihten Gaben (Triodion, Horologion, Hieratikon, Typikon, Kap. 49).
Vesper am Montag-, Dienstag- und Donnerstagabend (Vesper des Dienstags,
Mittwochs und Freitags): das 18. Kathisma (in der 5. Woche das 10., das 19.);
«Herr, ich rufe» auf 6 mit Prosomia des Triodions und des Menaions (für
Mittwoch und Freitag «Jetzt» das Kreuztheotokion des Menaions, BU, 26.
Februar 2026); die
Prokimena und Lesungen (Genesis, Sprichwörter); die Aposticha: das
Idiomelon zweimal, das Martyrikon, das Theotokion des Triodions; die
Troparien «Gottesgebärerin, Jungfrau», «Täufer Christi», «Bittet für uns»,
«Unter deine Barmherzigkeit»; «Himmlischer König, stärke den Glauben», das
Gebet des hl. Ephräm mit 16 Verneigungen, «Allheilige Dreiheit», Psalmen 33
und 144. Die vorgeweihten Gaben am Mittwoch und Freitag der 1. bis 6. Woche
und am Donnerstag der 5.: drei Stasen des Kathismas mit kleinen Litaneien
(Ausrufe der Lichtgebete 1–3); «Herr, ich rufe» auf 10: das Idiomelon
zweimal, das Martyrikon, Prosomia des Triodions und des Menaions des
folgenden Tages (am Freitag vier Martyrika des Oktoechos, «Ehre» des
Heiligen oder das Totengedenken des Tons, «Jetzt» das Dogmatikon; mit eigenem
«Ehre» des Heiligen am Mittwoch ist «Jetzt» das kleine Theotokion im Ton der
«Ehre»), eigene Stichiren des Triodions an den Freitagen der 1., 5. und 6.
Woche; Lichtgebete 1–3 still während der Litaneien, das Gebet des hl. Ephräm
nach «Jetzt dienen die himmlischen Mächte»; «Das Licht
Christi», «Meine Bitte steige auf», die Litanei für die zur Erleuchtung sich
Vorbereitenden ab Mittwoch der Kreuzverehrungswoche, «Jetzt dienen die
himmlischen Mächte», Kommunionvers «Kostet und seht», Entlassung mit dem
hl. Gregor Dialogos. Am Mittwoch der 5. Woche das 7. Kathisma und «Herr,
ich rufe» auf 30: ab «Die Sünder werden fallen» das Idiomelon zweimal, das
Martyrikon und drei Prosomia des Triodions, ab «Verloren ist mir die
Zuflucht» die alphabetischen Stichiren des hl. Andreas von Kreta mit ihren
eigenen Versen, «Ehre» «О неизреченнаго Твоего благоутробия», «Jetzt» «О
неизреченнаго снисхождения» (BU, 25. März 2026). Ein zweites (russisches)
Gedächtnis mit dem Zeichen der Doxologie oder des Polyeleos wird an
Werktagen der Fastenzeit nicht gehalten: der gewöhnliche Gottesdienst (hl.
Alexios am 12. Februar «kann auf Samstag verlegt werden», hl. Kyrill am 14.
Februar; BU, 25. und 27. Februar, 24. und 30. März 2026).
Ebenso ein Gottesdienst, den das Menaion mit Großer Vesper, das Typikon aber
ohne Zeichen hat (hl. Georg von Wladimir, 4. Februar). Ein Elternsamstag
verdrängt einen Heiligen ohne Polyeleos; die Vorgeweihte Liturgie davor ist
die gewöhnliche. Das Nachfest der Begegnung wird in der Fastenzeit nicht
gesungen: von den Stichiren des Menaions «des Festes 3 und des Heiligen 3»
(3.–6. Februar) nur die des Heiligen; ein «Ehre» ohne Theotokion erhält das
kleine Theotokion in seinem Ton, ohne beides das kleine Theotokion im Ton
der letzten Stichire (außer Mittwoch und Freitag); Gottesdienste aus dem
Anhang des Menaions nur in ihren eigenen Kirchen.
Die Typika
vor den vorgeweihten Gaben enden mit der Entlassung, ohne «Der Name des
Herrn sei gepriesen».


Die Sonntagabendvesper der Fastenzeit (Käsesonntag und 1.–5. Sonntag) wird
nach dem Montag datiert. Quellen: das Triodion und das Muster der
Богослужебные указания 2026 (22. Februar). Kein Kathisma. «Herr, ich rufe»
auf 10: vier Bußstichiren des Oktoichos (je die ersten zwei der Aposticha der
Sonntagabendvesper und des Montagsorthros), drei des Triodions, drei des
Menaions; «Ehre… Jetzt…» des Menaions. Einzug mit dem Weihrauchfass und das
große Prokimenon: «Не отврати лица Твоего» am Käsesonntag und am 2. und 4.
Sonntag, «Дал еси достояние» am 1., 3. und 5. Keine inständige Litanei.
Aposticha: das Idiomelon des Triodions zweimal und das Martyrikon, «Ehre…
Jetzt…» sein Theotokion (mit einem «Ehre» im Menaion dieses und das
Theotokion des Menaions). Dann die Troparien «Gottesgebärerin, Jungfrau» mit
Verneigungen, «Herr, erbarme dich» 40-mal, das Gebet des hl. Ephräm mit drei
Verneigungen und die Entlassung. Der Ritus der Vergebung ist nicht enthalten.
Für die Theotokia der Aposticha und den Dienst des Käsesonntags ist ein neuer
Import nötig.
²⁸ Orthros des Bräutigams (Triodion, Typikon Kap. 49). Als Datum gilt der
Große Montag, Dienstag oder Mittwoch, auch wenn der Gottesdienst am Vorabend
stattfindet. „Siehe, der Bräutigam kommt“ erklingt dreimal. Am Montag werden
die Kathismen 4–6 und Mt 21,18–43 gelesen, am Dienstag 9–11 und Mt 22,15–23,39,
am Mittwoch 14–16 und Joh 12,17–50. Nach jedem Kathisma folgt ein Sedalion,
nach dem Evangelium Psalm 50 und „Rette, Gott, Dein Volk“. Der Kanon des
hl. Kosmas beginnt am Montag mit Ode 1, am Mittwoch mit Ode 3. Am Dienstag
gehen die kleine Ektenie, das Kondakion und der Ikos dem Zweiodenkanon voraus.
An allen drei Tagen folgen die Oden 8 und 9 ohne Magnifikat, dreimal das
Exapostilarion „Dein Brautgemach“ und vier Stichiren zu den Lobpsalmen.
Am Mittwoch beschließt die Stichire der Nonne Kassia die Aposticha.
Mit `-typikon` wird das Synaxarion gelesen und die Troparien jeder Ode auf
zwölf wiederholt. Evangelienauslegungen, Väterlesungen und das Zusammentreffen
mit Mariä Verkündigung sind nicht enthalten.

⁶ Nach dem Horologion: Ps 50, 69 und 101 (so im Часослов (Horologion), M., 1980), «Слава в
вышних», «Сподоби, Господи», «Верую», Bittkanon an die Gottesgebärerin aus dem Oktoechos
(Kap. 9 des Typikons), mit dem Kehrvers «Пресвятая Богородице, спаси нас» („Allheilige Gottesgebärerin, rette uns“) und dem Sedalion
nach der 6. Ode, «Достойно есть», Trishagion; Troparien nach dem Wochentag und der Kirche (Kap.
52): «Небесных воинств» / «Память праведнаго» / «Спаси, Господи» / «Апостоли
святии» und «Правило веры», Troparion einer Herrenkirche oder einer Kirche der Gottesgebärerin, einer Kirche
eines Heiligen, «Боже отец наших», «Иже во всем мире», «Со святыми упокой»,
«Молитвами, Господи»; am Freitagabend — «Апостоли, мученицы», «Помяни,
Господи», «Яко начатки»; am Samstagabend — Kondakion des Tons; für einen Heiligen mit Zeichen
— sein Kondakion; in Vorfeier und Nachfeier — Kondakion des Festes. Vor einem
Fest mit Ganznächtlicher Vigil wird die Komplet nicht gefeiert.

⁷ Nach dem Horologion; Gebete des hl. Basilius des Großen — vom 22. September bis zum
Palmsonntag; nach der Entlassung — Ektenie «Помолимся о великом господине». Nach einer
Ganznächtlichen Vigil wird der Mitternachtsgottesdienst nicht gefeiert. Das Gebet an die Allheilige Dreiheit
«Всемогущая и животворящая» (sonntäglicher Mitternachtsgottesdienst) gibt das Horologion nur mit den
Anfangsworten — so wird es auch ausgegeben.

In der Karwoche (Typikon, Kap. 49) am Montag, Dienstag und Mittwoch der
Mitternachtsgottesdienst der Fastenzeit «вся с поклоны»: je 3 Verneigungen am
ersten Trisagion, bei «Kommt, lasst uns anbeten», bei jedem «Ehre» der 17.
Kathisma, beim Trisagion nach dem Glaubensbekenntnis; nach «Боже, ущедри ны»
das Gebet des hl. Ephräm mit 3 großen und 12 kleinen Verneigungen, dann
«Владыко Боже Отче Вседержителю», wieder je 3 bei «Kommt» und beim zweiten
Trisagion; keine Gebete des hl. Basilius (sie enden am Palmsonntag). Am
Donnerstag und Freitag derselbe werktägliche Gottesdienst ohne Verneigungen
(«упраждняются совершенно в церкви бываемыя поклоны»; «в соборных же храмах и
мирских поют в церквах»), mit den Entlassungen «Иже за превосходящую
благость» und «Иже оплевания». Am Donnerstag, Freitag und Samstag beginnt
er mit dem Vermerk «Полунощницу поем в келлиях. В соборных же храмах и
мирских поют в церквах» (Kap. 49; BU vom 6. April 2018). Am Palmsonntag und an der Verkündigung von
Dienstag bis Donnerstag keiner nach der Vigil. Großer Samstag: ²⁶. Die
Verkündigung am Großen Montag: keiner nach der Vigil am Palmsonntagabend; am
Großen Freitag der übliche Gottesdienst des Tages; am Großen Samstag der des
Großen Samstags mit Troparion und Kontakion des Festes bei «Ehre… Jetzt» (wie
in der Komplet: «кондак дне: Слава, и ныне, праздника», Kap. 48).

An den Werktagen der Großen Fastenzeit derselbe Gottesdienst «вся с поклоны»,
mit den Gebeten des hl. Basilius. Am Montag der ersten Woche «без поклонов:
точию по Честнейшую херувим, г поклоны великия, с молитвою Господи и Владыко
живота моего». Am Tag des Großen Kanons (Donnerstag der 5. Woche, bei
Verlegung Dienstag) «в келлиах без поклонов». Samstage und Sonntage der
Fastenzeit: die üblichen Samstags- und Sonntagsgottesdienste; keiner nach einer
Vigil (Verkündigung, Patronatsfest). Heilige mit Polyeleos: ³¹. Lazarus-Samstag:
der Samstagsgottesdienst (Kathisma 9), nach dem ersten Trisagion das Troparion
«Общее воскресение», nach dem zweiten das Kontakion «Всех радость Христос»,
«Herr, erbarme dich» 12-mal und die Entlassung, ohne «Помяни, Господи»
(Typikon, Kap. 49).

### Fasten- und Blumen-Triodion

| Zeitraum | Vesper | Komplet | Mitternachts-<br>gottesdienst | Orthros | Stunden | Typika | Liturgie |
|---|---|---|---|---|---|---|---|
| Vorbereitungswochen (vom Sonntag des Zöllners und Pharisäers bis zur Käsewoche) | ✅ ⁹ | ✅ ⁹ | ✅ ⁹ | ⚠️ ⁹ ¹⁷ | ✅ ¹⁷ ¹⁹ | ✅ ²⁰ | ⚠️ ¹⁶ |
| Große Fastenzeit, Werktage | ⚠️ ²⁷ | ⚠️ Große ¹⁴ | ✅ ⁷ | ⚠️ ¹⁸ | ✅ ¹⁹ | ✅ ²⁰ | ⚠️ Vorgeweihte Gaben ²⁷ (Mi, Fr; Do der 5. Woche) |
| Große Fastenzeit, Samstage und Sonntage (an Sonntagen Liturgie des hl. Basilius des Großen) | ✅ ¹⁷ | ❌ | ✅ ⁷ | ⚠️ Sonntage, Samstage ¹⁷ | ✅ ¹⁷ | ❌ | ✅ ¹⁷ |
| Erste und zweite Auffindung des Hauptes Johannes des Täufers und die 40 Märtyrer von Sebaste in der Fastenzeit | ⚠️ ³¹ | ⚠️ ³¹ | ✅ ³¹ | ⚠️ ³¹ | ✅ ³¹ | ✅ ³¹ | ⚠️ ³¹ |
| Verkündigung — Markuskapitel | ⚠️ ³² | ⚠️ ³² | ⚠️ ³² | ⚠️ ³² | ✅ ³² | ⚠️ ³² | ⚠️ ³² |
| Lazarus-Samstag | ✅ ¹⁷ | ✅ ¹⁴ | ✅ ⁷ | ✅ ¹⁷ | ✅ | — | ✅ ¹⁷ |
| Palmsonntag | ✅ ¹⁷ | — (Vigil) ¹⁴ | — (Vigil) ⁷ | ✅ ¹⁷ | ✅ ¹⁷ | — | ✅ ¹⁷ |
| Karwoche: Montag bis Mittwoch | ✅ ²⁰ | ✅ ¹⁴ | ✅ ⁷ | ✅ ²⁸ | ✅ ¹⁹ | ✅ ²⁰ | ✅ Vorgeweihte Gaben ²⁰ |
| Großer Donnerstag | ✅ ²⁴ (mit der Liturgie) | ✅ ¹⁴ | ✅ ⁷ | ✅ ²⁴ | ✅ ²⁴ | ✅ ²⁴ | ✅ ²⁴ |
| Großer Freitag | ✅ ²⁵ | ✅ ¹⁴ (am Donnerstagabend) | ✅ ⁷ | ✅ ²⁵ (Zwölf Evangelien) | ✅ Königliche ²⁵ | ✅ ²⁵ | — (wird nicht gefeiert) |
| Großer Samstag | ✅ ²⁶ (mit der Liturgie) | ✅ ²⁶ (am Freitagabend) | ✅ ²⁶ | ✅ ²⁶ (Grablegung) | ✅ ²⁶ | ✅ ²⁶ | ✅ ²⁶ |
| Pascha und Lichte Woche (Osterstunden) | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ |
| Thomassonntag (Antipascha) | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ |
| Sonntage von den Myrrhenträgerinnen bis zum Blindgeborenen | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ |
| Wochentage nach dem Thomassonntag bis zum Abschluss des Paschafestes | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Mittpfingsten | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Abschluss des Paschafestes | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Vorfeier der Himmelfahrt | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Christi Himmelfahrt | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Nachfeier und Abschluss der Himmelfahrt | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Sonntag der Väter des Ersten Ökumenischen Konzils | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Wochentage zwischen Himmelfahrt und dem Gedenksamstag vor Pfingsten | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Gedenksamstag vor Pfingsten | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ⁴ |
| Pfingsten | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ |
| Nachfeier und Abschluss des Pfingstfestes | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ |
| Sonntag Allerheiligen | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ |
| Sonntag aller Heiligen des russischen Landes | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ |

²⁹ **Pascha und Lichte Woche.** Für den Mitternachtsgottesdienst mit dem
Kanon des Großen Samstags, den Orthros mit der Osterpredigt des hl. Johannes
Chrysostomos, die Stunden und die Liturgie gilt das Datum des Ostersonntags.
Das Apodeipnon und ab Montag der Mitternachtsgottesdienst folgen den
Osterstunden. Die Typika enthalten die Lesungen des Tages. Am Freitag kommen
Gesänge und Lesungen der Lebenspendenden Quelle hinzu. Für die Vesper gilt
in dieser Woche das Datum des Abends. Am Ostersonntag wird Joh 20,19–25
gelesen. Am Donnerstag werden die acht Verse auf vier Auferstehungsstichiren
und vier Stichiren der Quelle verteilt, deren erste wiederholt wird.
Am Samstagabend beginnt der Thomassonntag. Mit `-typikon` werden um Mitternacht
zwölf Troparien je Ode mit den Versen der biblischen Oden gesungen. Zur Verkündigung siehe ³². Artosritus: die Gebete des Euchologions (Kap. 7, 8), die Rubriken nach der
Gemeindepraxis (BU vom 12. und 18. April 2026). An Pascha nach dem Gebet
hinter dem Ambo wird der Artos auf ein Analogion auf der Solea vor der
Königstür gelegt und beweihräuchert, «Lasst uns zum Herrn beten», das Gebet
zu seiner Segnung und die Besprengung mit geweihtem Wasser («Благословляется
и освящается артос сей», dreimal); das Analogion steht die ganze Lichte
Woche vor der Ikone des Erlösers. Am Lichten Samstag nach dem Gebet hinter
dem Ambo das Gebet zum Brechen des Artos; er wird am Ende der Liturgie beim
Kreuzkuss verteilt. Nach dem Bauen
`var/liturgy-admin import -v` ausführen (die Gebete des Euchologions). Am Lichten
Freitag folgt nach der Entlassung der Liturgie die Kleine Wasserweihe nach
der «Последование малаго освящения воды в пяток Светлыя седмицы» aus dem
Anhang der «Богослужебные указания на 2014 год» (S. 896–910): «Gepriesen ist
unser Gott», «Christus ist auferstanden» mit Versen, «К Богородице
прилежно» und Hypakoe, die Troparien «Еже радуйся» (6. Ton), Apostel
(Hebr., Zach. 306) und Evangelium (Joh., Zach. 14), die Litanei mit den
Bitten für das Wasser, das Gebet «Великий в совете», das Gebet der
Hauptneigung, die Weihe des Wassers mit dem Kreuz, Besprengung, Prozession
um die Kirche, inständige Litanei, das Gebet «Владыко многомилостиве» und die
österliche Entlassung. Texte: `small-water-bright-friday.hip` (der Scan in
HIP) im Verzeichnis `BU_DIR`, Adressen in `data/bu/units.yaml`; ohne
`BU_DIR` werden sie nicht importiert.

³⁰ **Thomassonntag (Antipascha).** Für die Vesper der Nachtwache gilt das Datum des
Lichten Samstags (2027-05-08), für die Matutin und die Gottesdienste am Sonntag
das Sonntagsdatum (2027-05-09). Die Vesper am Sonntagabend verwendet das
Menäon vom Montag. In der kleinen Komplet ersetzt Josephs Triodion die Oden
1, 8 und 9 des Kanons der Gottesmutter. Nach dem Neubauen die neuen Texte
mit `var/liturgy-admin import -v` einlesen.

³³ **Sonntage 3–6 der Osterzeit.** Für die Große Vesper und den Orthros
gilt jeweils das Datum des Sonntags. 2027 sind das der 16., 23. und 30. Mai
sowie der 6. Juni. Am Sonntag der Samariterin kommen Gesänge von Mittpfingsten
hinzu. An den letzten beiden Sonntagen enthält die Komplet die verfügbaren
Stichiren und Kanones des Tagesheiligen.

Ein Heiliger mit Polyeleos oder Vigil an diesen Sonntagen wird nach dem
Typikon (23. April, 4. Markuskapitel; 8. Mai, 2.) und den Liturgischen
Weisungen zum 2. Juni 2024 mit dem Sonntagsgottesdienst verbunden. 2027
betrifft das den 23. Mai (Apostel Simon der Zelot) und den 6. Juni
(Nikita der Stylit), 2029 den 6. Mai (Großmärtyrer Georg am Sonntag der
Samariterin). Der Gottesdienst von Mittpfingsten entfällt dann. Bei „Herr,
ich rufe“ erklingen 3 Auferstehungsstichiren, 3 des Triodions und 4 des
Heiligen, „Ehre“ die des Triodions, „Auch jetzt“ das Dogmatikon; es folgen
die Lesungen des Heiligen. Die Litija hat die Stichiren des Heiligen,
„Auch jetzt“ die des Triodions. Bei den Aposticha steht „Ehre“ die des
Heiligen und „Auch jetzt“ das Doxastikon des Triodions statt „Tag der
Auferstehung“. Bei der Brotsegnung wird „Gottesgebärerin, Jungfrau“ dreimal
gesungen, bei einem Vigil-Heiligen zweimal mit seinem Troparion. Der Orthros
hat Polyeleos und Megalynarion und nach dem Hypakoë die Sedalen des
Heiligen. Der Kanon des Paschafestes erklingt auf 6, der des Heiligen auf 4
und der des Triodions auf 4. Nach der 3. Ode folgen Kondakion, Ikos und
Sedalen des Heiligen, nach der 6. das Kondakion des Triodions. „Die du
geehrter bist“ entfällt. Bei den Lobpsalmen stehen 4 Auferstehungsstichiren
und 4 des Heiligen. Die Stunden wechseln die Kontakien des Triodions und
des Heiligen ab. Die Liturgie hat Seligpreisungen des Tones, des Triodions
(3. Ode) und des Heiligen (6. Ode). Prokimenon, Alleluja, Lesungen und
Koinonikon sind die des Sonntags und des Heiligen. Patronatsfeste fehlen
noch. Nach dem Neubau `var/liturgy-admin import -v` ausführen.

³⁴ **Wochentage nach dem Thomassonntag.** Für die Vesper gilt das Datum
des folgenden liturgischen Tages. Der erste Montag ist 2027 der 10. Mai.
Die Vesper am Thomassonntag ist auch über das Sonntagsdatum abrufbar.
Mittpfingsten fällt auf den 26. Mai, sein Abschluss auf den 2. Juni und
der Abschluss des Paschafestes auf den 9. Juni. An diesem Tag enthält der
Orthros auch den Kanon der Vorfeier von Christi Himmelfahrt.

Ein Heiliger mit Polyeleos oder Vigil an einem Wochentag (Montag bis
Freitag) wird nach dem Typikon (Kap. 50) und den Liturgischen Weisungen
mit dem Triodion verbunden. 2027 betrifft das den 13. Mai (Apostel
Jakobus), den 21. Mai (Johannes der Theologe, Vigil), den 3. Juni
(Konstantin und Helena) und den 7. Juni (Auffindung des Hauptes des
Vorläufers). Die Große Vesper hat 3 Stichera des Triodions und 5 des
Heiligen, seine Lesungen und bei der Vigil die Litija. Im Orthros erklingen
die Sedalen des Heiligen mit denen des Triodions bei „Ehre … jetzt“, der
Kanon des Triodions auf 6 und der des Heiligen auf 8 sowie die österliche
Katavasia. Bei den Lobpsalmen stehen 3 Aposticha des Tages und 3 Stichera
des Heiligen. Die Stunden wechseln die Kontakien ab. Die Liturgie ergänzt
Seligpreisungen, Prokimenon, Alleluja, Lesungen und Koinonikon des
Heiligen. Vor einer Vigil entfallen Komplet und Mitternachtsoffizium.
Sonntage: siehe ³³.

An einem Samstag wird der Heilige nach dem Typikon (Kap. 50, „Über die
Samstage der Pentekoste“) und den Liturgischen Weisungen 2020–2023 mit dem
Triodion verbunden. 2027 betrifft das den 22. Mai (Überführung der Reliquien
des hl. Nikolaus). Bei „Herr, ich rufe“ erklingen 8 Stichiren, 4 des
Triodions und 4 des Heiligen, „Ehre“ die des Heiligen, „Auch jetzt“ das
Dogmatikon des Tones. Die Aposticha sind die Auferstehungsstichiren des
Triodions mit den Sonntagsversen, „Ehre“ die des Heiligen, „Auch jetzt“ die
des Triodions. Bei der Brotsegnung wird das Troparion des Heiligen zweimal
gesungen, dann „Gottesgebärerin, Jungfrau“. Im Orthros kommen die Sedalen
nach den Kathismen nur aus dem Triodion. Nach dem Polyeleos folgen die
Sedalen des Heiligen, „Auch jetzt“ das des Triodions. Bei den Lobpsalmen
stehen 3 Stichiren des Triodions und 3 des Heiligen. Die Seligpreisungen
haben die Ode des Triodions und die 6. Ode des Heiligen. Das Theotokion
der Entlassung folgt am Samstag dem laufenden Ton. Ein zweiter Heiliger
des Tages (21. Mai 2022, hl. Arsenios) fehlt.

An Mittpfingsten und seinem Abschluss wird der Heilige nach dem Typikon
(23. April, 5. Markuskapitel; 8. Mai, 3.) und den Liturgischen Weisungen
zum 21. Mai 2025 mit dem Fest verbunden. 2026 betrifft das den 6. Mai
(Großmärtyrer Georg an Mittpfingsten) und den 13. Mai (Apostel Jakobus am
Abschluss). Eine Vigil wird einem Heiligen mit dem Vigil-Zeichen des
Typikons gefeiert, dessen Menäen-Gottesdienst Litija-Stichiren hat; sonst
ist der Gottesdienst ein Polyeleos. Das gilt für alle Heiligen des
Pentekostarions. Bei „Herr, ich rufe“ erklingen je 3 Stichiren des Festes
und des Heiligen (bei der Vigil je 4), „Ehre“ die des Heiligen, „Auch
jetzt“ die des Festes. Auf die
Lesungen des Festes (nicht am Abschluss) folgen die des Heiligen. Die
Aposticha sind die des Festes mit ihren Versen. Der Orthros hat die Sedalen
des Festes, den Polyeleos und die Sedalen des Heiligen. „Auch jetzt“ nach
dem Polyeleos ist das Sedalen des Triodions, bei der Vigil das Theotokion
der Menäen. Der erste Kanon des Festes erklingt auf 6, der des Heiligen auf
4 (bei der Vigil auf 4 und 6) und der zweite des Festes auf 4, mit der
Katavasia des Festes. Nach der
3. Ode folgen Kondakion und Sedalen des Heiligen, nach der 6. das Kondakion
des Festes. „Die du geehrter bist“ entfällt. Bei den Lobpsalmen stehen 3
Stichiren des Festes und 3 des Heiligen. Die Seligpreisungen haben den
ersten Kanon des Festes (3. Ode, am Abschluss 9.) und die 6. Ode des
Heiligen. Patronatsfeste und zweite Gottesdienste des Tages („11p“) fehlen
noch.
Nach dem Neubau
`var/liturgy-admin import -v` ausführen.

³⁵ **Christi Himmelfahrt und Nachfeier.** Im Jahr 2027 erklingt der Kanon
der Vorfeier am 9. Juni im Orthros zum Abschluss des Paschafestes.
Die neunte Stunde beginnt bereits mit dem Trisagion. Wählen Sie für die
Vigil den 10. Juni und für die Vesper mit dem großen Prokimenon den
11. Juni. Der Sonntag der Väter fällt auf den 13. Juni. Am 18. Juni
entfallen die alttestamentlichen Lesungen und der Polyeleos. Apostel und
Evangelium folgen der Tagesordnung. An den Wochentagen kommt der Dienst
des Tagesheiligen aus dem Menäon hinzu. Besondere Kombinationen mit
Polyeleos- und Patronatsfesten fehlen noch.

³⁶ **Gedenksamstag und Pfingsten.** Wählen Sie 2027 den 19. Juni für den
Gedenksamstag. Im Typikon-Modus folgt auf die Entlassung der Vesper
der Totengottesdienst. Für die Pfingstvigil gilt der 20. Juni. Die Vesper
mit den sieben Gebeten bei drei Kniebeugungen wird am Sonntag nach der
Liturgie gefeiert. Dafür gilt das Datum des Heilig-Geist-Montags,
der 21. Juni. Die Komplet enthält den Kanon zum Heiligen Geist.
Zum Festabschluss am 26. Juni entfallen Einzug und Lesungen der Vesper
sowie Polyeleos und Evangelium im Orthros. Die Liturgie hat die Lesungen
des Tages. Besondere Kombinationen mit Polyeleos- und Patronatsfesten
fehlen noch. Nach dem Neubau `var/liturgy-admin import -v` ausführen.

³⁷ **Sonntag Allerheiligen.** Für die Vigil und die Sonntagsgottesdienste
den 7. Juni 2026 oder den 27. Juni 2027 wählen. Im Morgengottesdienst beginnt
der Zyklus der Auferstehungsevangelien von Neuem. Unterstützt wird die
übliche Ordnung mit Vigil. Die Ordnung ohne Vigil und die Sonderordnung
für Allerheiligenkirchen fehlen noch.

³⁸ **Zweiter Sonntag nach Pfingsten.** Für die Vigil und die
Sonntagsgottesdienste den 14. Juni 2026 oder den 4. Juli 2027 wählen.
Die Ordnung folgt dem Juni-Menäum, die Lesungen für die Heiligen den
[liturgischen Anweisungen](https://patriarchia.ru/bu/2026-06-14).
Die kleine Vesper, das separate Moleben und die Ordnung für das
Patrozinium sind nicht enthalten.

³¹ **Polyeleos in der Fastenzeit.** Im julianischen Kalender gelten der
24. Februar und der 9. März. Für den Orthros der Auffindung gilt
`-date 2026-03-09 -service matins`, für die Liturgie der vorgeweihten Gaben
am Fest der 40 Märtyrer `-date 2027-03-22 -service liturgy`. 2028 wird
ihr Gottesdienst auf den 21. März verlegt.

Für die Märtyrer gilt nach Kapitel 48 des Typikons Matthäus §50 (im
Menaion §80). Fällt die Auffindung auf Dienstag bis Freitag der ersten
Woche, ist der Theodorsamstag als Variante gewählt. Die Kombination der
Kanones an besonderen Samstagen und Sonntagen ist teilweise umgesetzt. Der
Tag, den der Gottesdienst verlässt, übernimmt den des aufnehmenden Tages: in
der ersten Woche den Heiligen des Samstags (BU, 9. März 2022), am Mittwoch
der Kreuzverehrung und am Donnerstag des Großen Kanons den des Dienstags,
in der Komplet (BU, 22. März 2017 und 2018). Nach dem Neubau
aktualisiert `var/liturgy-admin import -v` den Textbestand.

³² **Markuskapitel zur Verkündigung.** Nach dem Neubau `var/liturgy-admin import -v`
ausführen. Für den 24.–26. März nach julianischem Kalender wählt
`-service mark_chapters` die passenden kirchenslawischen Rubriken aus
Kapitel 48 des Typikons. Mit `-service mark_chapters_all` erscheint der
gesamte Abschnitt. Der 7. April 2026 entspricht dem Großen Dienstag,
der 7. April 1991 der Kyriopascha. Stunden und Liturgie wurden für alle
35 möglichen Termine geprüft. An Kyriopascha folgt das Festevangelium im
Orthros auf die sechste Ode, am Montag bis Mittwoch der Lichten Woche
steht es vor dem Kanon.

Am Vorabend des Festes an einem Dienstag, Mittwoch oder Freitag der
Fastenzeit wird die Vesper ohne Kathisma und ohne Vorgeweihte Liturgie
gefeiert. Fällt das Fest auf einen Montag der 4.–6. Woche, wird am
Sonntagabend die Große Vesper mit Litija gefeiert. Fällt es auf einen
Donnerstag, übernimmt die Vorgeweihte Liturgie am Mittwoch die Stichiren
und drei Lesungen des Festes. Die Vesper des Festes selbst ist an den
Wochentagen der Fastenzeit, am Großen Montag bis Mittwoch und am Großen
Freitag mit seiner Liturgie verbunden; `-service vespers` gibt diese Liturgie
aus. Am Großen Donnerstag und Samstag ist die Vesper mit der
Basilius-Liturgie verbunden; das Programm verweist auf sie
(`-service liturgy`). Fällt das Fest auf den Großen Samstag, nimmt die
Vesper des Großen Freitags mit der Grablegung es auf: bei «Herr, ich rufe»
sechs Stichiren des Triodions und vier des Festes («Совет превечный»
zweimal), «Ehre» die des Triodions, «Auch jetzt» «Послан бысть»; nach den
Lesungen des Triodions die fünf des Festes; bei den Aposticha «Ehre» die des
Festes, «Auch jetzt» die des Triodions; das Troparion des Festes, «Ehre, auch
jetzt» «Благообразный Иосиф» (Kap. 48; BU vom 6. April 2018). Am Großen Montag bis Mittwoch gibt es den Festorthros
mit den Sedalen, dem Kondakion und den Triodien des Triodions. Am Großen
Donnerstag gibt es den Polyeleos-Orthros des Festes ohne Kathismen; sein
Kanon wird mit dem des Tages verbunden. Am Großen Freitag folgen Prokeimenon
und Evangelium des Festes auf das siebte Passionsevangelium, sein Kanon wird
mit dem Triodion verbunden. Am Großen Samstag folgen Polyeleos und
Evangelium des Festes auf die Lamentationen, und zu den Lobpsalmen kommen
seine Stichiren zu denen des Tages. Die Apodosis am 26. März (Synaxis des
Erzengels Gabriel) hat an Fastenwochentagen den Orthros mit Alleluja. In der
5. Woche werden Vorfest und Großer Kanon nach dem Typikon verlegt. Mit dem
Vorfest am Montag ist die Sonntagabendvesper die gewöhnliche (²⁷), mit «Ehre…
Jetzt…» des Vorfests und «Языка, егоже не ведяше» in den Aposticha; mit der
Apodosis am Montag hat «Herr, ich rufe» drei Stichiren des Triodions, vier des
Festes und drei des Erzengels, «Ehre… Jetzt…» des Festes dort und in den
Aposticha. Die Apodosis am Mittwoch der Kreuzwoche (Markus-Kapitel «Во
вторник вечера»): der Kanon des Festes mit seinem Irmos, der des Kreuzes und
die Triodien, danach der Irmos des Triodions. Nach der 3. Ode Kondakion und
Ikos des Festes, das Sedalion des Triodions und das des Festes; nach der 6.
Kondakion und Ikos des Kreuzes. Nur das Photagogikon; zu den Lobpsalmen die
Stichiren des Kreuzes vom Dienstagabend auf 4, «Ehre… Jetzt…» des Festes; die
Aposticha des Triodions. Der Erzengel wird verlegt. Für den Freitag gibt es
kein eigenes Kapitel: derselbe Dienst, mit den Stichiren des Kreuzes vom
Donnerstagabend. Die Apodosis am Donnerstag der 5. Woche (das Fest am
Mittwoch, der Große Kanon am Dienstag) wie am Montag, mit den Triodien der
Apostel; nach dem 2. und 3. Kathisma die Sedalien der Apostel aus dem Großen
Kanon («Светила богозрачная», «Апостольская двоенадесятице») mit ihrem
Theotokion. Komplet: am Vorabend des Festes die Große Komplet mit Litija; am
Abend des 23. März die gewöhnliche Große Komplet. Der auf den 24. verlegte
Heilige des 23. wird in der Komplet dieses Tages nach dem Kanon der
Gottesgebärerin gelesen. Fällt das Fest oder seine Apodosis auf einen Samstag
mit einem Vieroden-Kanon des Triodions (3., 4., Akathistos), wird dieser
«напреди, в четверток на повечерии» gelesen: nach dem Kanon der
Gottesgebärerin oder, mit dem Fest am Freitag, in der Großen Komplet seines
Vorabends vor der Litija. Nicht umgesetzt: die Komplet am Freitagabend
vor dem 24. bis 26. März (außer dem Vorfest am Akathistos-Samstag), die kleine Komplet
am Sonntagabend vor dem 26. März mit dem Fest am Sonntag («без поклонов… на
немже глаголем канон рядовый минеи») sowie der
Erzengel in der Komplet bei der Apodosis am Mittwoch der Kreuzwoche. Am
Abend des Festes in der Karwoche (vor dem 26. März): am Großen Montag die Große
Komplet mit der Dreiode, Verneigungen nur «по Слава в вышних, 3 поклоны: на
тристом 3 поклоны», das Gebet des hl. Ephräm mit seinen Verneigungen und 3 beim
letzten Trisagion, keine Verneigung bis zur Erde nach dem Irmos; am Dienstag
die Kleine Komplet ohne Verneigungen, mit der Dreiode; am Mittwoch «по
предписанному», wie an jedem Mittwochabend; am Palmsonntag ändert das Typikon
nichts; am Großen Donnerstag «повечерие поем малое, с трипеснцем. По тристом
кондак дне: Слава, и ныне, праздника» (Datum: Großer Freitag). Der Import
des Menaions für den 26. März liest das Kondakion des Erzengels nicht mehr
als Troparien der 6. Ode. Für die Korrektur ist ein neuer Import nötig.

### Was außerhalb des Kalenders noch fehlt

| Was | Stand |
|---|---|
| Kanon des Menaions in der Komplet (Vorfeiern, in die Komplet verlegter Gottesdienst eines Heiligen) | ⚠️ bei den Verlegungen der Verkündigung ³² |
| Hirmologion: Hirmen nach Tönen (zur Ergänzung der nur mit Anfangsworten angegebenen Hirmen); Kehrverse der 9. Ode in der Nachfeier und zum Abschluss | ✅ |
| Psalter in den Tagen des Triodions: Woche des Fleischverzichts und Käsewoche, Große Fastenzeit, deren 5. Woche, Karwoche («Устав о Псалтири») | ⚠️ Fleisch- und Käsewoche ⁹; Kathismen des Orthros an Werktagen der Großen Fastenzeit (einschl. der 5. Woche) ¹⁸; Stunden ¹⁹ und Vesper ²⁷, einschließlich Montag bis Mittwoch der Karwoche ²⁰ |
| Liturgie des hl. Basilius des Großen | ⚠️ nach dem Hieratikon (Служебник): eigene leise Gebete (für die Katechumenen, für die Gläubigen, der Darbringung, Anaphora, vor dem «Отче наш», der Hauptneigung, der Danksagung, des Verzehrens der Gaben), Einsetzungsworte «Даде святым Своим учеником…», Heiligung der Gaben «Хлеб убо сей…», «Чашу же сию…», «О Тебе радуется» (am Fest — dessen Zadostojnik), Entlassung des hl. Basilius (eigens erfasst: im Hieratikon von orthlib fehlt sie). Gefeiert am 1. Januar, an Geburt Christi und Theophanie, wenn sie auf Sonntag oder Montag fallen, und an deren werktäglichen Vortagen (mit der Vesper). Großer Donnerstag: ²⁴; Großer Samstag: ²⁶. |
| Liturgie der Vorgeweihten Gaben | ⚠️ Große Fastenzeit ²⁷ und Montag bis Mittwoch der Karwoche ²⁰ |
| Patronatsfest (`temple_feast`): Vigil «аще храм» („wenn es das Fest der Kirche ist“) | ❌ (das Merkmal steht den Regeln zur Verfügung) |
| Litija mit den Stichiren der Kirche bei der sonntäglichen Vigil (`-typikon`) | ✅ Erfordert `-temple` und ein Stichiron der Kirche im Korpus. Die eigene Litija des Festes hat Vorrang. |
| Entlassung in der Nachfeier eines Herrenfestes am Sonntag («Воскресый из мертвых» + die des Festes) | ⚠️ nur «Воскресый из мертвых» |
| Auswahl der kirchenslawischen Schrift | ❌ |
| Englische Texte | ⚠️ unveränderliche Texte und das Menaion, wo eine Übersetzung vorliegt; das Übrige kirchenslawisch |
| Kirchenslawisch in Zivilschrift (`cu-civil`) | ✅ alle Texte, mit Betonungszeichen: wo die Zivilschrift-Ausgaben von st-sergius.org (Menaion, Oktoechos, Triodien) den Text haben, wird er von dort genommen, mit ihrer Großschreibung und Zeichensetzung, die Betonung aus dem Kirchenslawischen übertragen (etwa 38 %); das Übrige wird umgewandelt (`internal/civil`: Titla nach einem aus diesen Ausgaben gelernten Wörterbuch aufgelöst, alte Buchstaben ersetzt, Betonung erhalten) |
| Deutsche Texte | ⚠️ 349 Texte (etwa 80–90 % des Abendgottesdienstes und der Liturgie auf Deutsch, 60 % der Komplet; keine wechselnden Gesänge aus Oktoechos und Menaion): unveränderliche Texte des Abendgottesdienstes, der Komplet und der Liturgie aus den Büchern der OBKD; das Übrige kirchenslawisch |

## Code-Struktur

| Verzeichnis | Zweck |
|---|---|
| `calendar/` | julianische Daten, Osterberechnung (Paschalion), Tageskontext (Ton, Morgenevangelium, fortlaufende Lesungen) |
| `internal/hip` | HIP → Unicode |
| `internal/orthlib` | Import der Texte von orthlib.ru |
| `internal/corpus` | Textspeicher (PostgreSQL) |
| `internal/liturgy` | Regeln → Plan → Gottesdienstbaum → Ansicht → HTML |
| `data/` | Vorlagen, Regeln, Übersetzungen der Oberfläche (i18n), Import-Manifest, Kalendertabellen |

## Lizenz

GNU Affero General Public License v3.0 — siehe [LICENSE](LICENSE).

Die Tabelle der fortlaufenden Samstags- und Sonntagslesungen in
`calendar/lectionary_weekend.go` beruht auf den Tabellen von A. A. Andrejew in
der Form, in der sie im Projekt
[Ponomar](https://github.com/typiconman/ponomar) (GPLv3) kodiert sind. Die Tabelle der
fortlaufenden Lesungen (`lectionary.tsv`) wird beim Import aus einer Ponomar-Kopie gelesen.

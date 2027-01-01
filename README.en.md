# orthodoxy-liturgical-service
Orthodox liturgical sequence generator (Russian Typikon).

[Русская версия (основная)](README.ru.md) · [Contents](README.md)

## Quick start

Requirements: Go, PostgreSQL, `unrar`, a local copy of orthlib.ru.

```sh
cp .env.example .env            # set DATABASE_URL, ORTHLIB_DIR, PONOMAR_DIR
scripts/extract-orthlib.sh      # RAR archives -> var/orthlib/*.hip
go build -o var/ ./cmd/liturgy-admin ./cmd/liturgy ./cmd/liturgy-web
# or with CMake: cmake -S . -B build && cmake --build build && cmake --install build
#   -> /opt/orthodoxy-liturgical-service/{bin,conf}; config conf/liturgy.env, tests: ctest --test-dir build
var/liturgy-admin migrate
scripts/extract-english.sh      # Coverdale PDF -> var/english/coverdale.txt (optional)
scripts/extract-german.sh       # OBKD books (PDF) and the hours (DE_HOURS_PDF, DE_SITE_DIR, also from .env) -> var/german (optional)
scripts/extract-st-sergius.sh   # st-sergius.org books (PDF) -> var/st-sergius (optional: civil script)
cp deu1912_usfm.zip var/bible/  # Luther 1912, USFM from ebible.org (optional: the German Apostle and Gospel)
var/liturgy-admin import -v           # Slavonic corpus (readings if PONOMAR_DIR); English if ENGLISH_MD_DIR / coverdale.txt, its Apostle, Gospel, Old Testament readings and psalm verses with PONOMAR_DIR; German if var/german exists
var/liturgy plan   -date 2026-11-12 -service first_hour      # JSON plan
var/liturgy render -date 2026-11-12 -service third_hour -mode kliros -o var/2026-11-12-cu-hour_third-kliros.html
```

### Running the server

After importing the corpus, start the backend and website in separate terminals. The backend listens on `127.0.0.1:8080` by default. Open the [website](http://127.0.0.1:8081/).

```sh
var/liturgy serve
var/liturgy-web
```

To use port `9090` for the backend, set the same port in the renderer URL passed to the website.

```sh
var/liturgy serve -port 9090
var/liturgy-web -backend http://127.0.0.1:9090
```

`-port` accepts values from 1 to 65535 and overrides only the port in `-addr host:port`. Set the website’s own address separately with `liturgy-web -addr 127.0.0.1:8081`.

## Services and options

Services: `vespers`, `compline` (small compline; great on its days), `midnight_office`, `matins` (joined to the
first hour unless `-standalone`), `first_hour`, `third_hour`, `sixth_hour`,
`ninth_hour`, `typika`, `liturgy` (St John Chrysostom; St Basil the Great on its days). Vespers and compline are dated
by the day they belong to: they are served the evening before. What is covered is in [Coverage](#coverage) below.

| Option | Meaning |
|---|---|
| `-date YYYY-MM-DD` | civil (Gregorian) date; `-julian` for old style |
| `-service` | `vespers`, `compline`, `midnight_office`, `matins`, `first_hour` … `ninth_hour`, `typika`, `liturgy` |
| `-reader` | reader's order, without a priest |
| `-deacon` | litanies by a deacon |
| `-standalone` | the hour on its own (usual beginning, dismissal); by default hours are joined as in parish practice |
| `-typikon` | the Typikon instead of parish practice where they differ: the canon of matins sung with the verses of the biblical odes; on summer Sundays the 17th kathisma instead of the polyeleos |
| `-litiya` | sing the litiya where the Menaion leaves it to the superior («аще изволит настоятель пети литию»: 6, 9 and 18 October, 16 November, 20 July O.S.). The service becomes a vigil: the litiya and the blessing of loaves at vespers, matins straight after it. Other days do not change |
| `-psalmody short\|sung\|read` | the psalm verses before the stichera where the beginning is sung: at «Господи, воззвах» from «Положи, Господи, хранение», at the praises when the doxology is sung — `short` (default: straight to the verse of the first sticheron), `sung` or `read`. With the doxology read the praises are read |
| `-temple <id>` | dedication of the church: an id from `liturgy-admin temples` (`data/calendar/temples.yaml`) or a Menaion day `me.MM.DD`; the temple's troparion and kontakion at the liturgy, its canon at Saturday matins ⁹ |
| `-lang cu\|cu-civil\|en\|de`, `-lang2 cu\|cu-civil\|en\|de` | language, parallel second language (untranslated texts fall back to Slavonic) |
| `-mode laity\|kliros\|seminarian` | laity, choir or seminarian (study notes in Russian) (`render`, `serve`) |

The web server takes the same options as query parameters
(`?date=…&service=…&mode=…&temple=…&psalmody=…`).

Church Slavonic text is Unicode; install the Ponomar Unicode or Monomakh fonts.

The margin names the book each text is taken from (Horologion, Menaion,
General Menaion, Octoechos, Hieratikon, Psalter, Irmologion, Apostle, Gospel),
where it changes; the short connecting formulas («Слава», «И ныне», «Аминь»,
«Господи, помилуй» thrice, exclamations, refrains, the verses before the
stichera) do not interrupt it. The common texts (the Trisagion, «Приидите»,
the Creed, «Господи, помилуй» 12 and 40) are marked as the book of the
service itself: the Hieratikon at the liturgy, the Horologion otherwise. On a
narrow screen it stands above the text.

## Sources and rules

The Irmologion's irmoi by tone (`ir.irmos.<tone>.<ode>.<n>`, 01glas–08glas)
complete the irmoi the Octoechos, the Menaion and the Triodion cite by their
first words («ирмос: Яко по суху:»): the same ode's irmos beginning so, of
the unit's tone first; abbreviations and variants («прпдбным» /
«преподобным») by the first words when they pick one irmos
(`Meta.completed_from`). About 200 are completed; ambiguous cues stay with a
warning. The 9th-ode refrains (`ir.pripev.*`) replace «Честнейшую» on the
feast, its apodosis, the synaxes after the Nativity and the Theophany («якоже
на самый праздник»; the Forerunner's canon with his own), and on the
Circumcision (01.01) and the Three Hierarchs (01.30) with their own.
The Irmologion (`orthlib.irmologion`) gives the biblical odes in three sets —
weekdays, Sundays and feasts, Great Lent — as `ir.ode.<ode>.<set>.<n>` with
the places «на 14 / 8 / 6 / 4» marked, and the refrains of the 9th ode at the
feasts (`ir.pripev.<feast>.*`: on the feast day instead of «Честнейшую», each
troparion with its refrain). The set follows the sign of the saint in the
Typikon: black (six-fold) and none — the weekday odes, katavasia after the
3rd, 6th, 8th and 9th odes, the doxology read; red (the great doxology sung,
polyeleos, vigil), Sundays, feasts, fore- and afterfeasts — the festal odes,
katavasia after every ode. The signs come from the Typikon's calendar
(ch. 48, `ty.<MM>.<DD>.sign.<N>` per commemoration): `<(:.>` black —
six-fold; the same sign in red — doxology; red `+` — polyeleos; `\+/` — vigil of a saint (a middle feast, ch. 47); `(+)` — vigil; none; the day takes its highest sign. The Menaion's
«славословие великое» (`me.<day>.matins.great_doxology`) counts only in a
fore- or afterfeast (no sign of its own) or without the Typikon. On a red day at weekday matins
«Свят Господь Бог наш» after the 9th ode, the praises with the saint's
stichera, the great doxology sung, no aposticha. The kathismata follow the «Устав о
Псалтири» of the Following Psalter (summer and winter order; on a feast day of
the winter order two kathismata at matins and the third at the vespers that
evening).

The General Menaion (`orthlib.obschminea`, keys `om.<rank>.*`) supplies what a
Menaion day lacks, from the common service of the saint's rank: on any day the
troparion, kontakion and the sessional hymn after the 3rd ode (not where the
Menaion says «тропарь праздника» — a forefeast or afterfeast — nor for
additional services `me.MM.DDp`); with a sign (great vespers) also the common
paremias (ch. 39), the aposticha, the prokeimenon of matins, and the
prokeimenon, Apostle, alleluia, Gospel and communion verse of the liturgy
(ch. 40). The rank comes from the day's own reference («на литургии служба
преподобническая», «чтения три стительская», «евангелие стительское»), else
from its Apostle and Gospel, else from its title (with a sign the last
commemoration, the Russian saint added after the Greek ones; without, the
first); copies carry `copied_from` (and `rank_from_title` when guessed).

## Coverage

✅ supported · ⚠️ partly (see the note) · ❌ not yet (the service reports
«ещё не реализовано») · — not served that day.
Vespers and compline are listed under the day they belong to: they are served the
evening before. Typika: the service in place of the liturgy on days without one
(after the Royal Hours, on weekdays without a feast and in Great Lent ²⁰).

### Books by language

What a language (`-lang`) lacks is what to look for; in its place the
Church Slavonic text is shown. A cell gives the share of the texts of the
book, or of a part of it, that are missing and what is missing (the most
first). `cu` (orthlib.ru, HIP) and `cu-civil` (the st-sergius.org editions,
the rest converted from the Slavonic) are complete. Where the existing texts
come from is told in "Sources and rules".

| Book / part | Texts | `cu` | `cu-civil` | `en` | `de` |
|---|---|---|---|---|---|
| Horologion | 442 | ✅ | ✅ | ⚠️ 67 % missing: theotokia, troparia, hymns, prayers, psalms, kontakia, verses not from the Psalter («God is with us») | ⚠️ 25 % missing: dismissal theotokia, the psalms of the midnight office, compline and matins, hymns, troparia, prayers; the hours are complete but for one Lenten kontakion of the ninth |
| Sluzhebnik | 369 | ✅ | ✅ | ⚠️ 68 % missing: the priest's prayers, exclamations, litany petitions, hymns, announcements | ✅ |
| Psalter | 62 | ✅ | ✅ | ⚠️ 3 % missing: 2 psalms | ❌ the kathismata (60 staseis) and 2 psalms |
| Irmologion | 1928 | ✅ | ✅ | ⚠️ 79 % missing: irmoi, refrains, magnifications (the verses of the selected psalms are there) | ⚠️ 58 % missing: irmoi, canon verses not from the Psalter, magnifications, refrains |
| Octoechos: the Sunday liturgy (troparia, kontakia, prokeimena, alleluia verses, beatitudes) | 160 | ✅ | ✅ | ⚠️ 78 % missing: beatitudes, troparia, kontakia | ⚠️ 3 % missing: the Saturday beatitudes of tone 3, 5 texts (pp. 960–961 are absent from the scan of Maltzew's Octoechos) |
| Octoechos: vespers, matins, compline, midnight office | 9640 | ✅ | ✅ | ⚠️ 97 % missing: all but the prokeimena and the verses of the aposticha | ⚠️ 35 % missing: canons (troparia, irmoi), theotokia, stichera, sedalens, exapostilaria, troparia |
| Menaion: troparia and kontakia | 1205 | ✅ | ✅ | ⚠️ 32 % missing: troparia, kontakia | ⚠️ 67 % missing: those Maltzew's Menologion lacks or the checks rejected |
| Menaion: variable parts of the liturgy | 3109 | ✅ | ✅ | ⚠️ 40 % missing: beatitudes troparia (from the canons), rubrics, theotokia, verses and prokeimena not from the Psalter | ⚠️ 37 % missing: beatitudes troparia (from the canons), theotokia, verses, communion verses and prokeimena not from the Psalter |
| Menaion: vespers and matins | 41301 | ✅ | ✅ | ⚠️ 90 % missing: canons, stichera, theotokia, irmoi, sedalens | ⚠️ 81 % missing: canons, stichera, theotokia, irmoi, sedalens, Old Testament readings |
| General Menaion | 2666 | ✅ | ✅ | ⚠️ 82 % missing: canons, stichera, theotokia, irmoi, sedalens | ⚠️ 77 % missing: stichera, theotokia, canons, sedalens, Old Testament readings, irmoi |
| Triodion: liturgy, troparia and kontakia | 297 | ✅ | ✅ | ⚠️ some 50 % missing: kontakia, troparia, rubrics | ⚠️ 26 % missing: kontakia, readings, troparia |
| Triodion: vespers, matins, hours | 7322 | ✅ | ✅ | ⚠️ 86 % missing: canons, irmoi, theotokia, stichera, refrains, sedalens, triadika | ⚠️ 69 % missing: canon troparia, irmoi, theotokia, stichera, refrains, sedalens, triadika, Old Testament readings |
| Royal Hours | 274 | ✅ | ✅ | ⚠️ 57 % missing: hymns, psalms, troparia, theotokia, kontakia | ⚠️ 8 % missing: the Apostles, the Gospels of the eves of the Nativity and the Theophany, a sticheron of the ninth hour of the Theophany |
| Typikon (rubrics) | 465 | ✅ | ✅ | ❌ | ❌ |
| Apostle and Gospel | 4016 | ✅ | ✅ | ✅ | ✅ |

### Ordinary year (Menaion + Octoechos)

| Day | Vespers | Compline ⁶ | Midnight<br>Office ⁷ | Matins | Hours | Typika | Liturgy |
|---|---|---|---|---|---|---|---|
| Weekday (Mon–Fri), saint without a sign | ✅ daily (for Wednesday and Friday «Now and ever» at «Lord, I have cried» and at the aposticha the Menaion’s cross-theotokion) | ✅ small | ✅ daily | ✅ daily | ✅ | ✅ ²⁰ | ✅ |
| Weekday, saint with a sign (polyeleos, vigil) | ✅ great / vigil ¹ | ✅ / — before a vigil | ✅ / — before a vigil | ✅ festal ² | ✅ | ❌ | ✅ |
| Weekday in an afterfeast or on the apodosis | ✅ daily | ✅ the feast's kontakion | ✅ daily | ✅ ⁵ | ✅ | ❌ | ⚠️ ⁸ |
| Fixed twelve feast on a weekday | ✅ vigil | — | — | ✅ festal | ✅ | ❌ | ✅ |
| Saturday (any) | ✅ daily or vigil (Friday evening) | ✅ (Friday evening) | ✅ Saturday | ⚠️ ⁹ | ✅ | ⚠️ ²⁰ | ⚠️ ⁴ |
| Sunday, saint without a sign | ✅ vigil with litiya for `-typikon -temple <id>` | ✅ (where there is no vigil) | ✅ Sunday | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sunday, saint with a sign | ✅ vigil (litiya if the Menaion has one) | ✅ / — before a vigil | ✅ Sunday / — after a saint's vigil | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sunday in an afterfeast or on the apodosis | ✅ vigil | ✅ the feast's kontakion | ✅ Sunday | ✅ ³ | ✅ ¹⁰ | ❌ | ✅ |
| Sunday with its own readings (before/after the Exaltation, the Nativity — of the Fathers —, the Theophany) | ✅ | ✅ | ✅ Sunday | ✅ | ✅ ¹⁰ | ❌ | ✅ ¹¹ |
| Feast of the Lord on Sunday (Exaltation, Meeting, Transfiguration) | ✅ vigil | — | — | ✅ festal | ✅ | ❌ | ✅ |
| Feast of the Theotokos on Sunday | ✅ vigil | — | — | ✅ ³ | ✅ the resurrectional troparion, «Слава» the feast's; the resurrectional and the feast's kontakia alternately (the resurrectional at the 1st hour) | ❌ | ✅ |
| Nativity of Christ, Theophany and their eves (Royal Hours) | ✅ the eve: on a weekday with the liturgy, on Saturday and Sunday apart ¹³ | ✅ great, with the litiya ¹⁴ | — on the feast | ✅ ¹⁵ | ✅ Royal ¹³ | ✅ after the Royal Hours ¹³ | ✅ the feast ¹², the eve ¹³ |
| 25 May, 13 September and 20 November (a sign, but no readings in the Menaion) | ❌ | ✅ | ✅ | ⚠️ not 25 May nor Sunday 20 November | ✅ | ❌ | ❌ |
| Vespers of the second day of a feast on weekdays (26 December, 7 January, 7 August, 15 September) | ✅ great: no kathisma, the great prokeimenon with its verses | — | — | — | — | — | — |

¹ Readings missing in the Menaion are taken from the General Menaion by the
saint's rank.

² Needs the matins Gospel in the Menaion (or «евангелие
святительское / преподобническое»). The canon by the Typikon, ch. 11 («аще ли
поется стаго полиелей: тогда не поется октоих»): the canon of the Theotokos
(the third canon of the tone's Sunday matins) with its irmos, then the
saint's; the Menaion's own canon of the Theotokos (a vigil, ch. 47) or of the
forefeast where it gives one; the katavasia after every ode, the irmos of
the last canon.

³ The Octoechos with the Menaion: eothinon Gospel (the cycle of eleven from
All Saints), evlogitaria, hypakoe, antiphons and prokeimenon of the tone; the
katavasia by season from `data/calendar/katavasia.yaml`.

⁴ By the Typikon, ch. 12 («Бог Господь»): «Апостоли, мученицы», the saint's
troparion and kontakion or «Помяни, Господи», «Со святыми упокой», «Яко
начатки»; the saint's prokeimenon, Apostle, alleluia, Gospel and communion
verse before the day's. On Dimitrievskaya parental Saturday (the last
Saturday before 26 October; a Saturday earlier when it falls on a great feast —
polyeleos or higher in the Typikon, great vespers in the Menaion), after the day's, for the departed: the
prokeimenon «Души их», the Apostle (1 Thess, зач. 270), the Gospel (John,
зач. 16), the alleluia verse and communion verse «Блажени, яже избрал».

At the Beatitudes, six Octoechos troparia are available in all eight tones.
When the Menaion prescribes an ode, four of the saint’s troparia precede
four from the Octoechos. For Saturdays in an afterfeast see ⁸.

Trinity Saturday uses the Pentecostarion for the Liturgy, with odes 3 and 6
at the Beatitudes following the pattern of Meatfare Saturday ¹⁶.
The readings are Acts 51, 1 Cor 163 and John 67 and 21 (pericope numbers).

⁵ As the Menaion of the afterfeast day gives it: at «Бог Господь» the feast's
troparion twice, «Слава» the saint's, «И ныне» the feast's (thrice the
feast's without the saint's); the feast's sessional hymns; the feast's canon
with its irmos on 8 and the saint's on 4, no Octoechos; the katavasia after
every ode, by the season or the feast's irmoi; after the 3rd ode the saint's
kontakion and sessional hymn, after the 6th the feast's kontakion and ikos;
the exapostilarion, «Слава, и ныне» the feast's; the feast's aposticha;
«Честнейшую» is sung (ch. 20). Afterfeast days with the great doxology (the
Synaxis of the Forerunner on 7 January etc.: the Menaion has its praises):
no aposticha, the praises and the great doxology; the Menaion's kontakia in
its order (after the 3rd ode the last but one with its ikos and the
sessional hymn, after the 6th the last with its ikos); at the 9th ode the
feast's refrains where the Menaion says «якоже на самый праздник» (26
December, 7 January), else «Честнейшую». The Synaxis of the Theotokos (26
December) by the Menaion: the Nativity's service (its canons on 12, the
exapostilarion thrice), the day's sessional hymns and praises, after the
3rd ode the feast's kontakion, ikos and ipakoi, after the 6th «Иже прежде
денницы» (kontakion and ikos cut from the Menaion by the manifest). The
apodosis on a weekday: «вся служба праздника» without the polyeleos and the
Gospel — the feast's troparion thrice, its sessional hymns, Psalm 50 read,
the feast's canons, the katavasia by the Menaion (the first canon's irmoi;
on 12 September and 13 August «Крест начертав»), the sessional hymn (ipakoi)
after the 3rd ode, the feast's kontakion and ikos after the 6th, the 9th ode
with the feast's refrains, the exapostilarion twice, the feast's praises, the
great doxology, the troparion; the saint of the day is not sung. So too at
vespers (no entrance or readings, the feast's stichera on 6, the prokeimenon of
the day, the feast's aposticha and troparion; on Friday evening «И ныне» the
dogmatikon of the tone), compline and the hours. A Saturday of the afterfeast
and the apodosis on Saturday are the same, with kathismata 16 and 17 (the
Octoechos is not sung, no sessional hymn after the 3rd kathisma). The
apodosis of the Entry (25 November), whose Menaion gives its own matins with
the saints, as an afterfeast day with the doxology.

An afterfeast day with a polyeleos or vigil saint whose service the Menaion
prints after the day's (9 September — St Joseph of Volokolamsk, 9 January —
St Philip, 12 January — St Sava of Serbia, 4 February — St George of
Vladimir, 16 August — the vigil of the Image not made by hands, 23 November —
St Alexander Nevsky) is combined by that service: at «Бог Господь» the
feast's troparion twice, «Слава» the saint's, «И ныне» the feast's (on 9
September also the troparion of the Ancestors of God); the saint's sessional
hymns, polyeleos, prokeimenon, Gospel and the sticheron after Psalm 50; the
feast's canon with its irmos and the saint's (on 12 January and 4 February,
where the saint's service stands alone, the feast's canon instead of the
Theotokos's), the feast's katavasia (9 September «Крест начертав»); after the
3rd ode the feast's kontakion and ikos and the saint's sessional hymn, after
the 6th the saint's kontakion and ikos; the saint's exapostilarion, «Слава,
и ныне» the feast's; the saint's praises, «И ныне» the feast's; the great
doxology. With a vigil matins follows vespers directly.

⁸ Weekdays and Saturday of the afterfeast and the apodosis: the beatitudes from
the feast's canon (3rd ode) and the saint's (6th), or by the Menaion; at a
feast of the Lord the entrance «Спаси ны, Сыне Божий, [the feast's refrain]»;
the troparion of the feast, of the church and of the saint, «Слава» the
saint's kontakion, «И ныне» the feast's (Typikon ch. 52: no hymns of a church
of the Lord in an afterfeast of the Lord, of the Theotokos in hers); the
prokeimenon, alleluia and communion verse of the feast and of the saint, the
day's and the saint's Apostle and Gospel (on Saturday too the day's first:
«апостол и еиглие прежде субботы…, таже праздника»; no Saturday hymns — the
Octoechos is not sung); the feast's zadostoinik (in the afterfeast of the Nativity and the Theophany
«Любити убо нам», «Недоумеет всяк язык» with their refrains).

The Saturdays after the Exaltation, the Nativity and the Theophany (the
Menaion, 15 September, 26 December, 7 January): the Saturday's own Apostle
and Gospel first, then the ordinary ones (unless the lectionary omits them)
and the saint's; after the Nativity also its own prokeimenon, alleluia and
communion verse («Помяну имя Твое», «Воскресни, Господи, в покой Твой»,
«Чашу спасения»), and on 30 December (the Nativity on Monday) the readings of
the Saturday before the Theophany follow its own; on 31 December (the
Nativity on Sunday) too, but it is the apodosis: the feast's prokeimenon,
alleluia and communion verse; with the Nativity on
Saturday there is no such Saturday: its Apostle and Gospel are read on the
apodosis, Friday 31 December, with the feast's prokeimenon, alleluia and
communion verse.

⁹ Saturday with «Бог Господь» (Typikon ch. 12), a saint without a sign: the
saint's troparion twice, «Слава, и ныне» the theotokion; kathismata 16 and 17,
the small litany after each; after the 16th the Octoechos's martyrs' sessional
hymns — two, after the 17th two and the one for the departed; the saint's canon
with its irmos, then the Octoechos's of the martyrs (the canon for the departed
is sung at compline on Friday), the katavasia the irmos of the last canon; the
saint's exapostilarion, «Слава» the Octoechos's «Иже и мертвыми и живыми», «И
ныне» the theotokion; the Octoechos's stichera of the praises are sung at the
aposticha — the martyrs' three with «Исполнихомся заутра», «И буди светлость»,
«Слава» the saint's idiomelon or «Слава, и ныне» their theotokion. A saint
with a sign (ch. 11) has the saint's own order — of the doxology (kathismata
16 and 17, the Menaion's sessional hymns where it gives them, else the
Octoechos's martyrs'; the saint's stichera at the praises, the great
doxology, no aposticha) or of the polyeleos and vigil, as on a weekday; no
Saturday canon of the Octoechos: «канон бцды прешедшия недели утренний» (the
third canon of the tone's Sunday matins) with its irmos, then the saint's,
or the Menaion's own canon of the Theotokos where it gives one («прилагается
же и канон бцды», ch. 47); the saint's exapostilarion twice, «Слава, и ныне»
the theotokion.

The church's canon on a Saturday is sung when the church is given with `-temple`
(ch. 11–13 and 49). A saint without a sign: the saint's canon, the church's, the
Octoechos's of the martyrs; for a six-fold saint, or a church of the Lord or of
the Theotokos, the church's canon goes before the saint's; with two saints the canon of a saint's
church is left out. The great doxology and higher: the canon of a church of the
Lord or of the Theotokos instead of «канон бцды»; that of a saint's church is
left out. «Аллилуиа»: the saint's, the church's, the Octoechos's. Saturdays of
the Triodion (Meatfare, Cheesefare, the 1st to the 4th of the Fast): the
church's canon first, and without `-temple` the canon of the Theotokos of the
past Sunday in its place. On the patronal feast itself nothing is added.

Saturday with «Аллилуиа» (ch. 13: a saint to whom the Menaion gives no
troparion; St Demetrius' Saturday too): instead of «Бог Господь» «Аллилуиа»,
tone 2, with the verses for the departed and the troparion «Глубиною
мудрости»; the Blameless with its troparia, the saint's canon and the
Octoechos's of the martyrs, after the 3rd ode the saint's sessional hymn,
after the 6th «Со святыми упокой» with the ikos; the Octoechos's praises and
aposticha. Vespers: at «Господи, воззвах» 3 stichera of the saint and 3 of
the martyrs from the Octoechos, «Слава, и ныне» the dogmatikon of the tone,
the Saturday prokeimenon, the Octoechos aposticha, the troparia «Апостоли,
мученицы» and «Помяни, Господи» with the theotokion. The hours have the same
troparia and the kontakion «Со святыми упокой». The liturgy has the same
troparia and kontakion, and the prokeimenon, epistle, gospel, alleluia and
communion verse for the departed after the day's.

Weekdays and Saturdays of a forefeast (5 and 14 August, 7 and 13 September, 20
November, 20 and 22–24 December, 2–5 January, 1 February): the forefeast's
troparion twice, «Слава» the saint's, «И ныне» the forefeast's, or thrice when
the saint has no troparion (5 and 14 August, 24 December, 5 January); the day's
kathismata with the Menaion's sessional hymns after the first two; its canons
without the Octoechos, the kontakia in the Menaion's order; the doxology is
read, on 13 September (the Renewal of the church) the great one is sung.
Saturdays of an afterfeast and its leave-taking: ⁵.

Days whose service the Menaion prints out of the usual order: 1 August is the
service of the Cross and the Maccabees with the great doxology; the vigil of
the All-merciful Saviour printed after it is sung with `-temple me.08.01m` (the
veneration of the Cross and the blessing of water are not in the template).
19 October is the prophet Joel and the martyr Varus; the polyeleos service of
St John of Rila is sung with `-temple me.10.19m`. On 2 August, 28 and 29
October and 21 December the vigil or polyeleos follows the service appended to
the day's (21 December with the forefeast of the Nativity).

On 27 June, 28 July and 24 August the Menaion prints two services: by default
the first, the ordinary saint's, is sung; the second (the thanksgiving for the
victory at Poltava, the Smolensk icon of the Theotokos, St Peter of Moscow) with `-temple me.06.27m`, `me.07.28m`,
`me.08.24m`. 20 July (the prophet Elijah) has the polyeleos, and a vigil with
`-litiya` or `-temple elijah`. 13 December, 30 May, 10 October and 29 February
follow the usual order; texts missing in the Menaion are taken from the General
and the Festal Menaion.

1 September (the beginning of the indiction, St Symeon, the forty women; ch. 48):
on a weekday the canons of the indiction, the women and the saint, the katavasia
«Крест начертав», matins without the polyeleos; on Sunday the women's service is
left out and the canons are the Sunday's, the Theotokos's, the indiction's and
the saint's. The polyeleos for a church of St Symeon is not implemented.

The Sunday after the Nativity (26–31 December), the kinsmen of the Lord: «Слава»
their troparion, «И ныне» the feast's; the canons: the Sunday's on 4, the
Theotokos's on 2, the feast's and the kinsmen's on 4 (on 26 and 31 December
without the Theotokos's, both canons of the feast on 6), the katavasia «Христос
раждается»; their kontakion, ikos, sessional hymns, exapostilarion and the
«Слава» of the praises. When the Nativity is a Sunday, their service is sung
on Monday 26 December with the feast, by that day's Menaion: vespers (on Sunday
evening) with the great prokeimenon, compline, matins (the feast's first canon
on 6, its second on 4, the kinsmen's on 4, the refrains at the 9th ode), the
hours and the liturgy (their Apostle and Gospel instead of the ordinary ones);
there is then no Sunday after the Nativity.

The Sunday apodosis of the Nativity (31 December): at «Господи, воззвах» 3
resurrectional stichera, 4 of the feast and 3 of the kinsmen of the Lord
(Joseph, David, James), the feast's litiya; of the Theophany (14 January): 3
resurrectional, 1 of Anatolius and 6 of the feast.

The weekdays after the Sundays of the Publican and of the Prodigal Son, and the
Saturday before the latter, are sung from the Octoechos and the Menaion as in
the ordinary period. Until that Saturday the kathismata are the winter ones:
three at matins, the 18th at vespers. The Meatfare week (after the Prodigal
Sunday) is lighter (Typikon, ch. 17): two kathismata at matins and the third at
vespers, no verses of the biblical odes even with `-typikon`, no canon of the
Theotokos at compline.

The Cheesefare week, Monday to Friday (the Triodion; the Typikon, 30 January, 1
and 2 February). Monday, Tuesday and Thursday: the service of the Octoechos and
the Menaion with the Triodion's sessional hymn after the 2nd kathisma, triodes
and aposticha; on Wednesday evening the prophecy of Joel, three bows and Psalm
33; no canon of the Theotokos at compline, on Wednesday evening the canon of the
saint of the Cheesefare Saturday. Wednesday and Friday: «Аллилуиа», the whole
canon of the Triodion, the Lenten end of vespers and matins, great compline. In
the days of the Meeting, on Wednesday and Friday: «Бог Господь», three bows, the
first triode of matins at compline; on the feast itself the triodes go to
compline of another day.

Transfers. The Meeting on the Meatfare Saturday: the feast alone, the service of
the departed on the Saturday before (before the Prodigal Sunday). 1 February on
that Saturday: the forefeast goes to Friday with Ss. Cyrus and John (31
January). 30 January, 24 February and the other saints with a polyeleos or a
vigil (27 January, 4, 11, 12 February) go from the Meatfare Saturday to Friday
and from Wednesday and Friday of the Cheesefare week to the day before; the
saint of that day takes their place. The Typikon says so only of 30 January and
24 February. It is silent on the apodosis of the Meeting on Tuesday or Thursday
of the week: here the feast's canon on 6 with the triodes, the Triodion's
aposticha and the doxology read.

The Meatfare Saturday (and the Saturday before the Prodigal Sunday, when the
service of the departed moves to it): at vespers the 18th kathisma, the martyrs'
stichera of the Octoechos and those of the Triodion, «Аллилуиа» in tone 8 with
its verses instead of the prokeimenon, the troparion «Глубиною мудрости»; at
compline «Со святыми упокой» and no canon — the canon of the departed is sung at
the panikhida after vespers; the Saturday midnight office. The panikhida is
printed at the end of vespers after the Trebnik's order (foma.ru): Psalm 90,
the great litany for the departed, «Аллилуиа» in tone 8, «Глубиною мудрости»,
«Благословен еси, Господи» with its troparia, the sessional hymn «Покой, Спасе
наш», Psalm 50, the Octoechos's canon for the departed in the tone of the week
(the Saturday's, as the Typikon has it: «канон рядоваго гласа мертвых») with
the refrain «Покой, Господи», after the 3rd ode the sessional hymn «Воистинну
суета», after the 6th the kontakion «Со святыми упокой» and the ikos, the
troparia «Со духи праведных», the augmented litany, the dismissal «Живыми и
мертвыми обладаяй» and «Вечная память». The texts orthlib lacks are cut out of
foma.ru's order put into HIP (`panikhida.hip` in `FOMA_DIR`, addresses in
`data/foma/units.yaml`) and have no English or German translation.

The Cheesefare Saturday (the holy ascetics): at vespers on Friday a prokeimenon,
the reading of Zechariah and a second prokeimenon, at the end «Буди имя
Господне» and Psalm 33; at matins the canon of the fathers with the 2nd ode and
its own katavasia, and the great doxology; at compline the canon of the departed
of the tone. With a polyeleos saint (12 and 24 February): great vespers and the
polyeleos; in the afterfeast of the Meeting: the feast's canon and katavasia.

The Sundays of the Publican and the Pharisee, of the Prodigal Son, of Meatfare
and of Cheesefare: the Octoechos and the Triodion, with the saint, the forefeast,
the Meeting, the afterfeast or the apodosis; with a vigil saint and on the
Meeting the litiya and the blessing of loaves, with `-typikon` and `-temple` the
church's stichera at the litiya. From the Prodigal Sunday the polyeleos has a
third psalm, «На реках Вавилонских». Compline has the Triodion's kontakion. The
Typikon sets out these combinations for the Three Hierarchs, 24 February and the
Meeting; the other great saints follow their pattern, and so do 1 February on
the Cheesefare Sunday and the afterfeast of the Theophany on the Publican Sunday.
On 11 January on the Publican Sunday (2010, 2037) the Typikon moves the service
of St Theodosius: the Resurrection is sung with the afterfeast and the
Triodion — at «Господи, воззвах» the Octoechos, the afterfeast, the Triodion;
at the canon the Resurrection's on 4, the feast's and the Triodion's; at the
liturgy the beatitudes of the Octoechos, the feast and the Triodion, the
readings of the day and the feast, the kontakia of the feast and the Triodion.
Missing: the canon of the saint whom the Triodion moves from these Sundays to
Friday's compline.

¹⁰ Typikon, ch. 52: the resurrectional troparion, «Слава» the saint's
(without one «Слава, и ныне»), «И ныне» the theotokion of the hour; the
resurrectional kontakion. A saint with a sign (doxology and higher, ch. 3–5):
the saint's kontakion at the 1st hour, at the others the resurrectional and the saint's
alternately. In a forefeast or afterfeast «Слава» the feast's, the kontakion
the feast's and the resurrectional alternately (with a great saint, the
feast's and the saint's). The Sunday of the Fathers: «Слава» theirs, their kontakion
and the forefeast's alternately («Рукописаннаго образа», in the forefeast
«Веселися, Вифлееме»); after the Nativity the troparia and kontakia of the
feast and of the saints (David, Joseph, James) alternately.

¹¹ By the rubrics of the Menaion (09.08, 09.15, 12.18, 12.26, 01.01, 01.07;
in the corpus `ms.<sunday>.*`): the Sunday's prokeimenon, Apostle, alleluia,
Gospel and communion verse — the tone's prokeimenon left out (except after
the Nativity: «прокимен гласа: и стых»); its readings before the ordinary
ones, these when the table of readings appoints them (the Fathers': «ряд
оставляется»), then the saint's. The Fathers: the resurrectional troparion
and theirs (in the forefeast also the forefeast's), «Слава» their kontakion,
«И ныне» the forefeast's. After the Nativity: the resurrectional troparion,
the feast's and the saints', «Слава» the saints' kontakion, «И ныне» the
feast's. In the afterfeast of the Nativity and the Theophany their
zadostoiniks («Любити убо нам», «Недоумеет всяк язык»).

The Sunday of the Fathers combines the resurrectional Beatitudes with
ode 3 of the Fathers and, on December 20–24, ode 6 of the forefeast.
The Sunday after the Nativity uses the resurrectional Beatitudes, the
appointed ode of the feast and ode 6 of David, Joseph and James.

When the Sunday before Theophany falls on January 1, St Basil’s liturgy
has the Sunday readings followed by those of the Circumcision. On Saturday
the Circumcision readings come first. The Menaion for December 26 specifies
the transfers. On the Saturday before the Exaltation, the Saturday readings
precede those of the feast on the apodosis of the Nativity of the Theotokos.
See ⁸ for Saturdays after the feasts and ¹³ for the eves.

¹² By the Menaion (12.25, 01.06): the liturgy of St John Chrysostom on the
feast itself when the eve is a weekday (St Basil's is served on the eve
then); the festal antiphons (Pss 110, 111, 109 and 113, 114, 117) with their
refrains and troparion, the entrance verse («Из чрева прежде денницы»,
«Благословен грядый»), the feast's troparion and kontakion, «Елицы во Христа
крестистеся» instead of the Trisagion, the prokeimenon, Apostle (Gal, зач.
209; Tit, зач. 302), alleluia, Gospel (Mt, зач. 3; зач. 6), the zadostoinik
«Величай, душе моя… Любити убо нам» / «…Недоумеет всяк язык», the communion
verse, the dismissal «Иже в вертепе родивыйся» / «Иже во Иордане креститися
изволивый». The feast on Sunday or Monday (the eve on Saturday or Sunday):
St Basil's liturgy on the feast itself.

¹³ The eve (the Menaion, 24 December, 5 January; 25 December, 6 January).
The Royal Hours on the eve, or, the feast falling on Sunday or Monday, on the
Friday before (no liturgy on that Friday): each hour's own psalms, «Слава»
the forefeast's troparion, «И ныне» the hour's theotokion, the stichera
(«Вифлееме, уготовися», «Днесь вод освящается естество») with the verses «Бог
от юга приидет» / «Сего ради помянух Тя», the canonarch's sticheron at the
9th hour, the prokeimenon, prophecy, Apostle, Gospel, the forefeast's
kontakion. After the 9th hour the typika (`-service typika`): the beatitudes
without troparia, the forefeast's kontakion; on the eve without the Creed,
ending with «Достойно есть» and the dismissal (the liturgy follows), on the
Friday with the Creed, «Буди имя Господне» and Psalm 33. The liturgy of a
weekday eve is vespers joined to St Basil's liturgy: «Господи, воззвах» with
four stichera twice on 8 and «Слава, и ныне», the entrance with the Gospel,
«Свете тихий», the prokeimenon of the day (on the Nativity's eve on Friday
the great «Кто Бог велий»), 8 / 13 readings, after the 3rd and the 6th the
reader's troparion with its verses («Тайно родился еси в вертепе», «Явился
еси в мире»), the choir singing its end; the small litany, the Trisagion,
the eve's prokeimenon, Apostle, alleluia, Gospel (not the ordinary ones), «О
Тебе радуется»; after the Nativity's liturgy its troparion and kontakion
before the candle. On the Theophany's eve, after the prayer behind the ambo,
the Great Blessing of Water by the Menaion (6 January): the troparia «Глас
Господень на водах», «Днесь вод освящается», «Яко человек», «Ко гласу
вопиющаго»; three readings from Isaiah, the prokeimenon «Господь
просвещение мое», the Apostle (1 Cor, зач. 143 from its middle), alleluia,
the Gospel (Mk, зач. 2); the great litany with the petitions for the water
(the priest secretly: «Господи Иисусе Христе, Единородный Сыне»); «Велий
еси, Господи» thrice and the prayer of blessing, «Сам и ныне, Владыко»
thrice; the prayer at the bowing of heads; the Cross plunged thrice with
the troparion «Во Иордане», the sprinkling, «Слава, и ныне» «Воспоим,
вернии»; then «Буди имя Господне». The texts are cut from the Menaion
(wb.*). On the feast itself the Typikon has no blessing of water.

The polychronion at the 9th Royal Hour is still missing.

The eve on Saturday or Sunday (the Royal Hours on Friday): St John
Chrysostom's liturgy at its time — on Sunday the Sunday's of the Fathers or
before the Theophany (note ¹¹), on Saturday the day's, with the Apostle and
Gospel «прежде субботе пред Рождеством / Богоявлением, и потом ряд» and the
forefeast's troparion and kontakion; in the evening great vespers apart
(`-service vespers` with the date of the feast): «Блажен муж» (the whole
kathisma on Saturday evening, the first antiphon on Sunday evening),
«Господи, воззвах» on 8, the entrance, the prokeimenon of the day, the
readings with the troparia; no Trisagion — after the small litany the
prokeimenon, Apostle, alleluia, Gospel (the Nativity's: Gal, зач. 207, Mt,
зач. 53), the augmented and evening litanies, no aposticha; on the Theophany's eve,
after the exclamation, the Great Blessing of Water (the same order); the
dismissal; then the feast's troparion and kontakion. The Saturdays before the Nativity
and the Theophany read their own Apostle and Gospel before the ordinary
ones; on the weekdays and Saturdays of a forefeast the liturgy has the
forefeast's troparion and the saint's, «Слава» the saint's kontakion, «И
ныне» the forefeast's (ch. 52: «дне же не глаголется»).

¹⁴ Great compline by the Horologion: Pss 4, 6, 12, 24, 30, 90, «С нами Бог»
with its verses (Is 8–9), «День прешед», «Безплотное естество», the Creed,
«Пресвятая Владычице» and the other supplications, the troparia; Pss 50,
101, the prayer of Manasseh, the troparia «Помилуй нас, Господи»; Pss 69,
142, «Слава в вышних Богу». On the Nativity and the Theophany (the Menaion):
the beginning with the deacon, the feast's troparion instead of «Просвети
очи моя», its kontakion instead of «Помилуй нас, Господи»; after «Слава в
вышних» the litiya in the narthex: the stichera of the litiya, the litany
«Спаси, Боже, люди Твоя» (by the Hieratikon, as at vespers), the
aposticha, «Ныне отпущаеши», the feast's troparion thrice (on the Theophany
the blessing of the loaves), «Буди имя Господне», Psalm 33 — and matins. In
Great Lent, from the 2nd to the 6th week, Monday to Thursday evenings:
«Сподоби, Господи», the canon to the Theotokos of the Octoechos, «Господи
сил» with its verses, «Господи, аще не быхом», the prayers, St Ephrem's
prayer with the prostrations, «Нескверная», «И даждь нам», the forgiveness,
the litany «Помолимся о великом господине».

On Monday through Thursday evenings of the first week, Psalm 69 and the
day’s portion of St Andrew’s Great Canon precede Psalm 4. The Octoechos
canon is omitted. Enter the following liturgical date, Tuesday through Friday.

On the Sunday evenings of Great Lent, from Cheesefare Sunday to the 5th (the
Triodion, Cheesefare Sunday; Typikon, ch. 49), Small Compline with the Lenten
bows: three bows at «Слава в вышних» and after the Trisagion, «Боже, ущедри
ны» instead of «Молитвами святых отец», the prayer of St Ephrem with the
prostrations, the Trisagion, «Господи, помилуй» 12 times, «Нескверная». No
canon of the Theotokos, since the vigil was served the night before («аще было
бдение, канон Богородице не глаголется»). On the evening of the Sunday of
Orthodoxy, the canon of the holy prophets by Theophanes, tone 5, and the
stichera of the prophets, tone 1 (from the Triodion; after the import).

On the Friday evenings of Great Lent (Typikon, ch. 49), Great Compline without
the bows: after the first Trisagion «Апостоли, мученицы», «Помяни, Господи»,
«Мати святая»; after the second «Помилуй нас, Господи»; the canon for the
departed of the tone (the Octoechos's second Saturday canon, with «Покой,
Господи»), then the canon of the coming Sunday's saint of the Menaion when he
has no sign and no feast falls then («последование минеи, прилучающихся святых
в субботы и недели… тако творим во всех пятках в вечер»); «Достойно есть», the
kontakion «Со святыми упокой» after the Trisagion, the short dismissal. On
Friday of the 1st week, St Theodore's troparion «Велия веры», «Вся паче
смысла» and kontakion «Веру Христову». On Friday of the 5th week, Small
Compline with the canon for the departed; with the forefeast of the
Annunciation on the Akathist Saturday, with its four-ode canons. On Friday of
the 6th week, Great Compline with the troparion «Общее воскресение», the
Triodion's canon by St Andrew of Crete, tone 1 (after the import), the irmos
«Сотвори державу» instead of «Достойно», the feast's kontakion.

On the Saturday evenings before the 1st to the 5th Sunday and Palm Sunday no
Compline: the vigil is served. The Typikon gives the Compline «аще же несть
бдения» only for the preparatory Sundays.

In Holy Week (Typikon, ch. 49), on the Sunday, Monday, Tuesday and Wednesday
evenings, the triode of St Andrew of Crete of the next day is sung (from the
Triodion, after the import): the irmos twice, the troparia with the refrain
«Слава Тебе, Боже наш, слава Тебе», the sessional hymn after the first ode,
at the end of each ode the irmos by both choirs; after the Trisagion the
kontakion of the Triodion. On Sunday evening, Small Compline with the Lenten
bows, the kontakion «Иаков рыдаше». On Monday and Tuesday evenings, Great
Compline with the bows and the usual troparia, the irmos of the 9th ode with a
prostration instead of «Достойно», after the Trisagion the kontakion of the day
and «Господи сил» as usual. On Wednesday evening, Small Compline without the
bows (they cease in church after the Presanctified), the kontakion «Хлеб
прием», after the dismissal three bows «вси равно косно». The Compline of
On Thursday evening (dated Holy Friday), Small Compline with the triode of
Holy Friday (tone 8, odes 5, 8, 9: «Мрак души моея»), the kontakion «Нас ради
распятаго», the dismissal «Иже за превосходящую благость». Friday evening's
Compline is dated Holy Saturday: Compline always belongs to the next day.

The Menaion's canons at the complines of Lent (Typikon, ch. 49; distributed
as in the Богослужебные указания of 2026) are read after the canon of the
Theotokos, on Sunday evening after the Creed. From Monday evening of the 2nd
week, the services of the saints from Lazarus Saturday to Thomas Sunday, one
day an evening in order («поются в повечериих каноны минеи, имущих прилучитися
святых, от субботы лазаревы до недели фомины»). These evenings take other
services of the Menaion:
- 28 February in a common year: St Cassian;
- Tuesday and Thursday evenings of the 4th week: the saint of Wednesday and
  of Friday (the Cross's canon at matins);
- from the 4th Sunday's evening: the saints of the Great Canon's Thursday (by
  the Triodion), the Akathist Saturday and the 5th Sunday;
- Monday and Tuesday evenings of the 6th week: the Annunciation's forefeast
  and its leave-taking with the Archangel, when they fall in Holy or Bright
  Week («в мимошедших днех шестыя недели»).

On Wednesday evening of the 5th week, Small Compline in the cells without bows
or canons, the kontakion «Душе моя» after the Trisagion. Saints of these days
with a sign are not distributed. The 5th Sunday's saint is sung on Tuesday
evening, since Friday's compline is in the cells.

The order of the saint's service (BU of 3 March 2026, after Sirnikov): the
Octoechos's canon of the Theotokos and the saint's canon, without irmoi, ode
by ode together, with the molebnye refrains «Пресвятая Богородице, спаси нас»
and to the saint («Преподобне отче Кассиане, моли Бога о нас»); «Glory» the
saint's last troparion, «Both now» the theotokion. After ode 3 the saint's
sedalen and its theotokion (cross-theotokion for Wednesday and Friday); with
a kontakion of the saint «Glory, both now» the sedalen of the Theotokos there
and the kontakion and ikos after ode 6, otherwise the sedalen of the
Theotokos after ode 6. After ode 9 the saint's stichera of «Lord, I have
cried» with the refrain, «Glory» the doxasticon or the last sticheron, «Both
now» the theotokion (cross-theotokion for Wednesday and Friday); then «It is
truly meet». On Sunday and Friday evenings the saint's canon is read alone in
the same order. The refrain is built at import from the service's title
(`me.MM.DD.compline.refrain`): the rank in the vocative, the name as the
day's hymns have it or by its ending, «(имярек)» when it is not found.

A polyeleos on Monday: Small Compline on Sunday evening without the canon of
the Theotokos, with the saint moved there, the saint's kontakion after the
Trisagion (BU of 9 March 2026). Before a feast or a saint with a litiya
(the Annunciation on a Sunday or Monday too) no compline: the vigil is served
the evening before. The forefeast on the Saturday of the 3rd or 4th week:
Great Compline without bows on Friday evening, the forefeast's troparion
instead of «Просвети очи», the Octoechos's canon for the departed, the
forefeast's kontakion after «It is truly meet» (ch. 48). The leave-taking of
the Annunciation on Monday: «канон рядовый минеи» of 26 March on Sunday
evening.

The Annunciation on Great Friday: Small Compline on Thursday evening with
the triode of Great Friday, after the Trisagion the kontakion of the day,
«Glory, both now» the feast's kontakion. The Annunciation on Holy Saturday:
the compline «in the cells» on Friday evening with the canon of the Lament of
the Theotokos, after the Trisagion the kontakion of the day, «Glory, both
now» the feast's kontakion (ch. 48).

¹⁵ Matins of the Nativity and the Theophany by the Menaion, as festal
matins: «Бог Господь» and the feast's troparion thrice (on the Theophany its
own, not the Menaion's first: the Royal Hours' troparia precede it), two
kathismata with their sessional hymns (no third), the polyeleos and its
sessional hymn, the anabathmoi, prokeimenon, Gospel, after Psalm 50
«Всяческая днесь…» at «Слава… И ныне…» instead of «Молитвами апостол /
Богородицы», and the sticheron; two canons with the katavasia (both irmoi),
the ipakoi after the 3rd ode, the kontakion and ikos after the 6th, the 9th
ode with the Irmologion's refrains, the exapostilarion thrice, the praises,
the great doxology. The Menaion canon parser was fixed: the ipakoi is taken
as the sessional hymn after the 3rd ode, the 9th ode's refrains and rubrics
no longer become troparia (this also fixed 06.29, 08.15, 09.14, 01.01), the
Nativity's 7th ode lacking a heading after the ikos. On Sunday the same:
«воскресно ничтоже поем» (the Typikon, 24 December). The magnification with
the selected psalm comes from the Irmologion («Псалми избраннии») on every
feast it gives (the Nativity and the Entry of the Theotokos, the Exaltation,
the Nativity of Christ, the Theophany, the Meeting, the Annunciation, the
Nativity and the Beheading of the Forerunner, Ss Peter and Paul, the
Transfiguration, the Dormition): the clergy sing it, the choir repeats it,
and sings it after each verse of the psalm; «Слава, и ныне: Аллилуиа»
thrice. Saints with a sign whose Menaion has no magnification get the
Irmologion's common one of their rank (venerable, hierarch, martyr,
apostle, the bodiless powers), the saint's name in the vocative in place of
«имярек» («святителю отче Николае»), with the common selected psalm; the
rank is the one used for the General Menaion, the name comes from the day's
title. Several saints («отец наших», «мучеников»), women saints, princes of
no other rank, or a name not found: no magnification is supplied. The
Menaion's own magnifications get the common psalm of the rank; those of the
icons of the Theotokos, the selected psalm of her Nativity.

Not ready: exact
pairing of the 9th-ode refrains with the second canon's troparia.

¹⁶ The liturgy of the preparatory weeks by the Lenten Triodion (orthlib,
`tp.<day>.*`). The Sundays of the Publican, the Prodigal, meatfare,
cheesefare: the typical antiphons, the beatitudes of the tone on 6 and the
Triodion's 6th ode on 4 (with its «Слава» and theotokion); the
resurrectional troparion and kontakion (and the temple's), «Слава» the
Triodion's kontakion, «И ныне» «Предстательство»; the Menaion's saint is not
sung on the Sundays of the Publican and the Prodigal («поем в пяток на
повечерии»), on cheesefare Sunday he is; the prokeimenon and alleluia of the
tone, on meatfare and cheesefare Sundays their own («Велий Господь наш»,
«Помолитеся»); the Sunday's Apostle and Gospel (the lectionary's: the
Triodion's); «Хвалите Господа». The meatfare Saturday of the departed: the
beatitudes on 8 from the 3rd and 6th odes of the Triodion's canon; «Глубиною
мудрости», «Слава» «Со святыми упокой», «И ныне» «Тебе и стену»; the
prokeimenon «Души их во благих водворятся», the day's readings and the
departed's (1 Thess, зач. 270; Jn, зач. 16), alleluia and communion verse
«Блажени, яже избрал». The cheesefare Saturday of the venerable fathers: the
beatitudes on 8 from the 3rd and 6th odes; «Боже отец наших», «Слава» their
kontakion; «Восхвалятся преподобнии», the day's readings and the fathers'
(Gal, зач. 213; Mt, зач. 43), alleluia «Насаждени в дому Господни»,
communion verse «Радуйтеся, праведнии». The other weekdays: the ordinary
liturgy of the Menaion and the Octoechos with the readings of weeks 34–36;
no liturgy on Wednesday and Friday of cheesefare week (unless a feast). The
Meeting in these weeks: the festal liturgy. Its afterfeast is shortened by
the Typikon (2 February): the apodosis is moved — from the Prodigal Sunday,
Monday or Tuesday of meatfare week to its Friday; from Wednesday–Saturday to
Tuesday of cheesefare week; from meatfare Sunday and Monday to Thursday of
cheesefare; from Tuesday and Wednesday to cheesefare Saturday; from
Thursday–Saturday to cheesefare Sunday; on cheesefare Sunday the feast is kept
one day (the Saturday before the Prodigal Sunday is not named by the Typikon:
the apodosis is on Friday, as from the Prodigal Sunday). On the meatfare
Saturday the afterfeast is left out. A Sunday of the afterfeast: the
beatitudes of the tone on 4, the Triodion's 6th ode on 4, the feast's ode of
the day on 4; the resurrectional troparion and the feast's, «Слава» the
Triodion's kontakion, «И ныне» the feast's; the day's prokeimenon, Apostle,
alleluia, Gospel and communion verse; at the hours the kontakia of the
Triodion and the feast in turn. The apodosis on Sunday: the Triodion's 3rd
ode, the feast's 9th; the prokeimenon, Apostle, alleluia, Gospel and
communion verse of the day and of the feast (the Typikon breaks off at
«прокимен дне, и праздника»: the rest as on the feast itself on a Sunday).
Cheesefare Saturday: the feast's ode (at the apodosis the 9th) on 4 and the
fathers' 6th on 4; the troparia of the feast and the fathers (and the
temple's), «Слава» the fathers' kontakion, «И ныне» the feast's; the
prokeimenon, alleluia and communion verse of the feast and the fathers; the
readings of the day and the fathers. The apodosis moved to a weekday: the
feast's 9th ode on 6; the feast's troparion, «Слава, и ныне» its kontakion;
the feast's prokeimenon, alleluia and communion verse, the day's Apostle and
Gospel; at the hours the feast alone. The other weekdays: the ordinary
afterfeast liturgy. Vespers and matins on these days: not ready (as the other
days of the Triodion).

¹⁷ The Saturdays and Sundays of Great Lent by the Lenten Triodion
(`tp.<day>.*`) and the Typikon (ch. 49): the 1st Saturday (St Theodore the
Recruit), the 2nd–4th (parental), the 5th (the Akathist), Sundays 1–5. The
liturgy: on Sundays St Basil's; the beatitudes of the tone and, where the
Triodion says so, an ode of the day's canon (Sunday 1: the 6th, the Cross:
the Cross's 3rd), on Saturdays the 3rd and 6th odes of the saint's canon (St
Theodore's, the Akathist's); the resurrectional troparion, the temple's and
the day's («Пречистому образу», St Gregory Palamas, «Спаси, Господи», St John
of the Ladder, St Mary of Egypt), the resurrectional kontakion, «Слава» the
Triodion's, «И ныне» «Предстательство»; on the Sunday of the Cross «Кресту
Твоему» instead of the Trisagion and «Знаменася»; prokeimena, alleluia and
communion verses by the Triodion (Sunday 1 «Благословен еси, Господи Боже
отец наших», 3 «Спаси, Господи, люди Твоя», 4 the tone's and «Восхвалятся
преподобнии»; Sunday 2 «вся служба стительская»: the hierarch's prokeimenon,
readings, alleluia, communion verse from the General Menaion); the day's
readings from the lectionary and the second ones — the saint's, the
departed's, the Theotokos's (by the rubrics' pericopes). Parental Saturdays:
«Апостоли, мученицы», «Помяни, Господи», «Слава» «Со святыми упокой», «И
ныне» «Тебе и стену»; the day's prokeimenon, alleluia, communion verse and
the departed's. The hours (also on the Sundays and Saturdays of the
preparatory weeks): the resurrectional troparion, «Слава» the day's, the
Triodion's kontakion; on Saturdays the day's troparion and kontakion, on
parental ones the departed's. The Sundays' vespers (Saturday evening, the
vigil): «Господи, воззвах» on 10 — the Octoechos's (resurrectional, of
Anatolius) and the Triodion's (4; the 2nd Sunday the hierarch's on 4, the
4th and 5th the saints' on 3), «Слава» the Triodion's, «И ныне» the
dogmatikon of the tone; «Господь воцарися»; the Octoechos's aposticha,
«Слава» the Triodion's, «И ныне» a theotokion in its tone (the Cross:
«Слава, и ныне» the Triodion's); «Богородице Дево» twice and the day's
troparion (the 2nd Sunday: thrice); the Menaion's saint at compline. St John
of the Ladder's troparion by the Triodion: «Пустынный житель». The Sundays'
matins: the Sunday order of the Octoechos with the Triodion for the
Menaion — the day's troparion at «Слава» of «Бог Господь»; «Непорочны»
instead of the polyeleos; after Psalm 50 «Покаяния отверзи ми двери», «На
спасения стези», «Помилуй мя, Боже», «Множества содеянных»; the canon:
resurrectional 4, the Theotokos's 2, the Triodion's 8 (Sunday 1:
resurrectional 4, Cross-and-Resurrection 2, Theotokos 2, Triodion 6); the
Triodion's katavasia on Sundays 1 and 3, else «Отверзу уста моя»; the
Triodion's sessional hymn after the 3rd ode (Sunday 2 with «Ныне время
делательное», 4 and 5 with the saint's kontakion and ikos), after the 6th
the Triodion's kontakion and ikos (1, 3), St Gregory's (2) or the Sunday's;
the eothinon exapostilarion, «Слава» the Triodion's, «И ныне» its
theotokion; the praises: the Octoechos 4 and the Triodion 4, «Слава» the
Triodion's idiomelon («паки тойже», 1 and 3) or the Gospel sticheron. The
1st Saturday's matins (St Theodore the Recruit): the Saturday order with
«Бог Господь», the Triodion for the Menaion — «Велия веры» twice, «Вся паче
смысла»; kathismata 16 and 17, after the 16th the Octoechos's martyrs'
sessional hymn, after the 17th the saint's; the temple's canon (the
Theotokos's) on 6 and the saint's on 8, the katavasia «Отверзу уста моя»;
after the 3rd ode his sessional hymn, after the 6th his kontakion and ikos;
his exapostilarion and its theotokion; his praises on 4 with «Слава» and «И
ныне»; his aposticha with «Праведник яко финикс», «Насаждени в дому
Господни», «И ныне» «Владычице, приими молитвы» (cited by its first words in
the Triodion, given in full by the General Menaion). 
The matins of the parental Saturdays (meatfare, the 2nd, 3rd and 4th of
Lent; not when the Forerunner's head, the Forty Martyrs or the Annunciation
falls on them): «Аллилуиа» for the departed (meatfare in the 8th tone, Lent
in the 2nd) with «Блажени, яже избрал», «И память их», «Души их»; the
troparia «Глубиною мудрости» twice and «Тебе и стену» (meatfare) or
«Апостоли, мученицы» twice, «Помяни, Господи», «Мати святая» (Lent);
kathisma 16 with the Octoechos's martyrs' and departed sessional hymns;
«Непорочны» in two stases with the refrain «Благословен еси, Господи», the
litany for the departed between them; the troparia «Святых лик» (of the
meatfare Saturday), «Аллилуиа» thrice, the litany for the departed with
«Боже духов» (typed from the Служебник, `data/texts/parish.yaml`), the
sessional hymn «Покой, Спасе наш», «От Девы возсиявый»; the canon: meatfare
— the church's (the Theotokos's) on 6 and the Triodion's on 8 with its 2nd
ode and katavasia, after the 3rd ode the Triodion's sessional hymn; Lent —
the Menaion's with its irmos on 6 and the church's on 4, from the 6th ode the
Triodion's four-ode canon, after the 3rd the Menaion's sessional hymn;
after the 6th «Со святыми упокой» and the ikos «Сам един еси»; the
exapostilaria for the departed («Живыми и мертвыми», «Упокой рабы Твоя»;
Lent: «Небо звездами», from the 2nd Saturday); the praises on 4 (the
Triodion's or the Octoechos's martyrs'), «Слава» the departed idiomelon; the
doxology read; the Octoechos's aposticha (Theophanes's for the departed),
meatfare: «Слава» Damascene's and the Triodion's theotokion; «Благо есть»,
the troparia, the augmented litany.
The matins of the Akathist Saturday (the 5th of Lent; not on the
Annunciation): «Бог Господь» in the 8th tone, the troparion «Повеленное
тайно» thrice; kathisma 16, the small litany, the Akathist's first station
(«Взбранной Воеводе», ikoi 1–3 with their kontakia, «Взбранной Воеводе»);
kathisma 17, the second station; Psalm 50 and the canon: odes 1–5 the
church's (the Theotokos's of the Sunday Octoechos) with its irmos and the
Akathist's «Радости приятелище», odes 6–9 the Akathist's with its irmos and
the Triodion's triodes, the katavasia «Отверзу уста моя»; after the 3rd ode
the third station and the sessional hymn «Великий воин», after the 6th the
fourth (the 13th kontakion thrice, the first ikos again, «Взбранной
Воеводе»); the exapostilarion «Еже от века»; the praises on 4, «Слава, и
ныне» «Языка, егоже не ведяше»; the great doxology, the troparion, the
litanies. The homily on the Akathist and the synaxarion are not read.

The matins of Lazarus Saturday (the Triodion, the Typikon, ch. 49): «Бог
Господь», the troparion «Общее воскресение» thrice; kathisma 16, the small
litany, the sessional hymn «Ущедрив Марфины и Мариины слезы», «Слава, и
ныне» the same; kathisma 17 with the resurrectional troparia «Ангельский
собор», the small litany, the sessional hymn «Источник премудрости», «Слава,
и ныне» the same; «Воскресение Христово видевше», Psalm 50; the canon: odes
1, 3–5 the Triodion's two canons, odes 6–9 both triodes (the irmos twice),
the katavasia «Воду прошед»; «Честнейшую» is not sung; after the 3rd ode
the sessional hymn «Вкупе предстасте», «Слава, и ныне» «Проведый вся»; after
the 6th the kontakion «Всех радость Христос» and the ikos; «Свят Господь Бог
наш»; the exapostilarion «Словом Твоим» twice, «Слава, и ныне» «Лазарем Тя
Христос»; the praises on 8 with the Triodion's verses at the last two,
«Слава» «Велие и преславное чудо», «И ныне» «Преблагословенна еси»; the
great doxology, the troparion, the litanies, the dismissal. The commentary
on John and the synaxarion are not read; the canon follows Psalm 50 directly
(the Typikon: «и прочая по обычаю»).

Matins includes both canons of St Theodore. On the second Sunday the praises
include five resurrectional stichera and three of St Gregory Palamas, then the
idiomelon with its verse and again at Glory. On parental Saturdays the beatitudes
include the Octoechos troparia. For all six Saturdays including Lazarus Saturday,
`-service vespers` on Saturday returns Friday's vespers with its readings and
the Presanctified liturgy. For the Annunciation on Saturday, five feast readings
are added and Great Compline with Litiya follows. On Sunday the vigil starts
with Great Vespers. Matins combines the feast and the Triodion.

¹⁸ The matins of the weekdays of Great Lent (Monday to Friday of the six
weeks) — with «Alleluia», by the Typikon (ch. 49, «thus let matins be … all
the holy Forty Days») and the Horologion: instead of «God is the Lord»,
Alleluia in the tone of the week with the verses «My soul waketh early unto
Thee» and the Trinity hymns of the tone (the first with the day's ending:
«at the intercessions of Thy bodiless powers», «of Thy Forerunner», «by the
power of Thy Cross», «of Thine apostles and St Nicholas»); three kathismata
by the Lenten rule of the Psalter (ch. 17; the 5th week its own); after the
1st the Octoechos's sessional hymns, after the 2nd and 3rd the Triodion's
(Joseph's and Theodore's), «Glory: the same»; the canon of the Menaion with
the triodes of the Triodion (`tp.w<week>_<day>.*`, no Octoechos), with
-typikon the Lenten biblical odes on 14; after the 3rd ode the saint's
sessional hymn, after the 6th his kontakion and ikos; the katavasia — the
irmos of the last triode, in the 3rd and 6th odes without a triode the
Menaion's irmos after the ode only; «Glory to Thee, our God, glory to Thee»
and «Let us bless the Father» as in the Triodion; after the 9th «It is truly
meet», the Trinity photagogikon of the tone thrice with the day's ending;
the praises and the doxology read; the aposticha: the Triodion's idiomelon
twice, the martyricon, the theotokion (on the 6th Friday «Glory» the
idiomelon «Having completed the soul-profiting», «Both now» the same);
«It is good», «Standing in the temple of Thy glory», «Lord, have mercy» 40,
«Christ our God, the Existing One», «O Heavenly King», the prayer of St
Ephrem — and the first hour.

On Thursday of week five, matins includes Kathisma 8, the Life of St Mary
of Egypt in two readings, the Great Canon, the triodes, the Triodion
synaxarion and the Beatitudes. The extraction script also needs
`hiptexts/zhitia/01mar.rar`. Transfers for the Annunciation and the Menaion
synaxarion are not implemented.

Not ready: the martyrs' sessional hymn after the 6th ode where the saint has
no kontakion; the readings at the kathismata; the prostrations.

Wednesday and Friday of the Cross week (the Triodion, the Богослужебные
указания 2026): the Cross's canon in place of the Menaion's, with the
triodes; the Cross's irmos except at odes 3 and 6 without a triode; at ode 6
the Cross's irmos is the katavasia. After ode 3 the Cross's sessional hymns,
after ode 6 its kontakion and ikos, on Wednesday after ode 9 its
exapostilarion. At the hours and the typika the Cross's kontakion «Не ктому
пламенное оружие». The veneration of the Cross is not included. Re-import
for the Cross's canon.

¹⁹ The Lenten hours, on the weekdays of the six weeks of Lent and on
Wednesday and Friday of the cheesefare week, by the Horologion («аще же
аллилуиа…») and the Triodion (Monday of the 1st week: «сей образ и чин
должен быти во всю святую четыредесятницу»): «Аллилуиа» after the psalms;
the kathisma of the day by the rule of the Psalter (Typikon, ch. 17; none at
the 1st hour on Monday and Friday, at the 9th on Friday, nor in the
cheesefare week); the hour's troparion thrice with its verses («Заутра
услыши глас мой», «Господи, Иже Пресвятаго Твоего Духа», «Иже в шестый
день», «Иже в девятый час»), «Слава, и ныне» the hour's theotokion; at the
6th hour the Triodion's troparion of the prophecy, prokeimenon, reading
(Isaiah; Joel in the cheesefare week), prokeimenon; the Lenten troparia
instead of the kontakion; «Господи, помилуй» 40, «Иже на всякое время»,
«Честнейшую», the exclamation, the prayer of St Ephrem with prostrations
(three great at the 9th hour), the prayer of the hour. The weekdays of the
preparatory weeks have the ordinary hours of the Menaion. The Meeting on a
Sunday of the preparatory weeks (the Menaion, 2 February): the
resurrectional troparion, «Glory» the feast's, «Now and ever» the hour's
theotokion, the kontakia of the feast and of the Triodion alternately (the
feast's at the 1st and 6th hours); the Meeting falling on Monday of the 1st
week is sung on the Cheesefare Sunday, and Monday has the Lenten hours. The
readings of the Ladder are not given.

On Holy Monday through Wednesday all four hours use the kontakion of the day. Terce and Sext have kathismata 7 and 8, 12 and 13, and 19 and 20 respectively. Sext includes a reading from Ezekiel. Nine Gospel readings at Terce, Sext and None cover Matthew through John 13:32. For the Annunciation see ³².

²⁰ The typika without a liturgy by the Horologion. On a weekday without a
feast or a saint with a sign (the weekdays of the preparatory weeks too):
Psalms 102 and 145, «Единородный Сыне», the beatitudes, «Помяни нас», «Лик
небесный», the Creed, «Ослаби, остави», «Отче наш», the kontakia,
«Господи, помилуй» 12, «Всесвятая Троице», «Буди имя Господне», Psalm 33,
the dismissal. On the weekdays of Great Lent and on Wednesday and Friday of
the cheesefare week the Lenten ones («в великую четыредесятницу не глаголем
изобразительныя псалмы»): the beatitudes sung slowly with «Помяни нас,
Господи» to every verse (read without it in the cheesefare week), «Помяни
нас, Господи / Владыко / Святый» with prostrations, … the kontakia,
«Господи, помилуй» 40, «Честнейшую», «Боже, ущедри ны», the prayer of St
Ephrem with prostrations; vespers follows. The kontakia: the
Transfiguration's, the day's (Monday the bodiless powers', Tuesday the
Forerunner's, Wednesday and Friday the Cross's, Thursday the apostles' and
St Nicholas's) and the temple's — in a church of the Lord the temple's
first, then the day's and the saint's; «Слава» «Со святыми упокой», «И
ныне» «Предстательство» (a church of the Theotokos: its kontakion;
Saturday: the martyrs' «Яко начатки»).

On Holy Monday through Wednesday the Typika include the day's kontakion,
then the patron saint's if applicable. In a church dedicated to the Theotokos
her kontakion follows “Now and ever”. On Wednesday the prayer “O most merciful
Master” and the rite of forgiveness replace the usual dismissal.

For these three dates both `vespers` and `liturgy` give Vespers with the
Liturgy of the Presanctified Gifts on the day itself. Kathisma 18, ten
stichera, the entrance with the Gospel and readings from Exodus and Job
precede “Let my prayer arise” and Matthew 24:3–35, 24:36–26:2 or 26:6–16
respectively. Separate Vespers are unsupported. For the Annunciation see ³².

Typika on Sundays, feasts, afterfeasts and days of ranked saints are pending.

²¹ Palm Sunday (the Triodion, «на литургии»): St John Chrysostom's liturgy
with the festal antiphons (Ps 114 with «Молитвами Богородицы», Ps 115 with
«Спаси ны, Сыне Божий, возседый на жребя», Ps 117 with the troparion «Общее
воскресение»), the entrance verse «Благословен грядый во имя Господне», the
troparia «Общее воскресение», «Слава» «Спогребшеся», «И ныне» the kontakion
«На престоле на небеси» (no resurrectional or temple hymns), the prokeimenon
«Благословен грядый», the Apostle (Phil 4:4–9), the alleluia «Воспойте
Господеви песнь нову», the Gospel (John 12:1–18), the zadostoinik — the irmos
of the 9th ode «Бог Господь, и явися нам», the communion verse «Благословен
грядый». At the hours «Общее воскресение», «Слава» «Спогребшеся», the
kontakion «На престоле». The Annunciation on this day: ²².
The all-night vigil of Palm Sunday (the Triodion, the Typikon, ch. 49) is
the feast's only, without the Sunday Octoechos. Vespers: «Блажен муж» — the
whole kathisma; «Господи, воззвах» on 10 — the Triodion's five idiomela,
each twice, «Слава, и ныне» the first («Днесь благодать Святаго Духа»); the
entrance, «Господь воцарися»; three readings (Gen 49, Zeph 3, Zech 9); the
litiya with the Triodion's idiomela, «Слава, и ныне» «Прежде шести дней»; the
aposticha with the verses «Из уст младенец» and «Господи Господь наш»,
«Слава, и ныне» «Днесь благодать»; «Общее воскресение» twice, «Спогребшеся»
once; the blessing of loaves. Matins: «Бог Господь», «Общее воскресение»
twice, «Слава, и ныне» «Спогребшеся»; kathismata 2 and 3 with the
Triodion's sessional hymns (at «Слава, и ныне» another one); the polyeleos
(no «Непорочны») and its sessional hymn; the first antiphon of the 4th tone,
the prokeimenon «Из уст младенец», the Gospel (Mt 21:1–11, 15–17);
«Воскресение Христово видевше» is not sung, «но абие псалом 50»; the prayer
for the blessing of the palms; «Слава, и ныне» «Днесь Христос входит»,
«Помилуй мя, Боже», «Днесь благодать»; St Cosmas's canon «Явишася источницы»
(odes 1, 3–9), the irmos twice, the katavasia the irmos «оба лика»; after the
3rd ode the hypakoe «С ветвьми воспевше», after the 6th the kontakion and
the ikos; «Честнейшую» is not sung; no exapostilarion — «Свят Господь Бог
наш»; the praises on 6 (the first two stichera twice — our reading of
«повторяюще два»), «Слава, и ныне» «Прежде шести дней»; the great doxology,
«Общее воскресение». The canon's troparia are not repeated up to 12; the
readings (homilies, synaxarion) are left out; no magnification (neither the
Triodion nor the Typikon gives one).
Lazarus Saturday (the Triodion, the Typikon, ch. 49): the typical antiphons;
the beatitudes on 8 — the 3rd ode of the first canon (4) and the 6th of both
canons (2 + 2), «Слава» and «И ныне» the glory and theotokion of the second
canon's 3rd ode (the 6th has none; our arrangement — the Triodion says only
«песнь 3-я и 6, на 8»); the Sunday entrance verse («воскресый из мертвых»:
the day is «образ воскресения»; neither the Triodion nor the Typikon names
it); the troparion «Общее воскресение», «Слава, и ныне» the kontakion «Всех
радость Христос»; «Елицы во Христа» instead of the Trisagion; the prokeimenon
«Господь просвещение мое», the Apostle (Heb 12:28–13:8), the alleluia
«Господь воцарися», the Gospel (John 11:1–45), «Достойно есть», the communion
verse «Из уст младенец»; the ordinary dismissal. At the hours the day's
troparion and kontakion. See ¹⁷ for matins and vespers.

²² The Annunciation in Great Lent, the hours (the Menaion, 25 March, «аще
случится…»). On a weekday: the Lenten hours with their kathismata and the
feast's troparion and kontakion, «без поклонов» (no prayer of St Ephrem; at
the end of the 1st hour with three great prostrations, then «Христе, Свете
истинный»); at the 6th hour the Triodion's troparion of the prophecy and the
reading. On a Saturday: the feast's troparion and kontakion. On the Sunday of
the Cross: the resurrectional troparion, «Слава» the Cross's and the feast's,
the kontakia of the Cross and of the feast, alternately by the hour (the
Cross's at the 1st). On the 4th and 5th Sundays: the resurrectional troparion,
«Слава» the feast's; the Triodion's and the feast's kontakia alternately. On
Lazarus Saturday and Palm Sunday: the feast's troparion, «Слава» «Общее
воскресение»; the feast's and the day's kontakia alternately.

For Holy Week and Bright Week see ³².

²³ The Annunciation in Great Lent, the liturgy (the Menaion, 25 March). On a
weekday: vespers joined to St John Chrysostom's liturgy: at «Господи,
воззвах» the Triodion's idiomelon twice (without the martyricon), its three
prosomoia, the feast's three and the archangel's three, «Слава, и ныне»
«Послан бысть»; the entrance with the Gospel, «Свете тихий», the day's
prokeimena and readings (Genesis, Proverbs) and the feast's two («Вниде
Моисей», «Господь созда мя»), the small litany, the Trisagion; then the
prokeimenon «Благовестите», the Apostle, alleluia, Gospel, the zadostoinik
«Яко одушевленному» and the feast's communion verse. On the 3rd and 4th
Saturdays and the Akathist Saturday: «все праздника», the beatitudes from the
feast's canon, odes 3 and 6. On the Sunday of the Cross (St Basil's liturgy):
the beatitudes of the tone on 4, the feast's 3rd ode on 4 and the Cross's 6th
ode on 4; the resurrectional, the Cross's and the feast's troparia, «Слава»
the Cross's kontakion, «И ныне» the feast's; «Кресту Твоему» for the
Trisagion; the prokeimenon, Apostle, alleluia, Gospel and communion verse the
feast's first, then the Cross's; «Яко одушевленному». On the 4th and 5th
Sundays (St Basil's liturgy): the beatitudes of the tone on 6 and the feast's
on 4; the resurrectional and the feast's troparia, «Слава, и ныне» the feast's
kontakion; the readings and the rest the Sunday's first, then the feast's; the
feast's zadostoinik. On Palm Sunday: the beatitudes of the feast's 3rd ode on
4 and Palm Sunday's 6th ode on 4; the entrance verse «Благовестите день от
дне»; the feast's troparion and «Общее воскресение», «Слава» «На престоле»,
«И ныне» «Взбранной»; Palm Sunday's prokeimenon, then the feast's; the
feast's Apostle, alleluia, Gospel and communion verse, then Palm Sunday's; the
zadostoinik «Бог Господь». The beatitudes «on N» count «Слава» and «И ныне».

On Lazarus Saturday the feast’s readings precede those of Lazarus. For Holy Week and Bright Week see ³².

²⁴ Holy Thursday (the Triodion, the Typikon, ch. 49). Matins: the beginning
as on Thursday of the 5th week, «Аллилуиа» in the 8th tone, the troparion
«Егда славнии ученицы» thrice; no kathismata; the Gospel (Lk 22:1–39),
Psalm 50 without «Спаси, Боже, люди Твоя»; St Cosmas's canon (odes 1, 3–9),
the irmos twice, the katavasia the irmos; after ode 3 the sessional hymn of
the 1st tone, «Слава» of the 3rd, «И ныне» of the 4th; after ode 6 the
kontakion «Хлеб прием» and the ikos; the Magnificat; the exapostilarion
«Чертог Твой» thrice; the praises read, the idiomela on 4, «Слава, и ныне»
«Егоже проповеда»; the doxology read; the aposticha with their verses,
«Слава» «Нрав твой льсти», «И ныне» «Тайноводствуя»; «Благо есть», the
Trisagion, the troparion, the augmented litany; the 1st hour joined. No
prostrations (no prayer of St Ephrem). The 1st hour: the troparion, «И
ныне» «Что Тя наречем»; the prophecy's troparion «Заушенный», a
prokeimenon, the reading (Jer 11:18–12:15), a prokeimenon; the kontakion
«Хлеб прием». The 3rd, 6th and 9th hours «просто», with the day's troparion
and kontakion. The typika: the beatitudes read, «Помяни нас», «Лик
небесный», the Creed, «Ослаби», the Lord's Prayer, the kontakion, «Господи,
помилуй» 40, «Всесвятая Троице», the dismissal. Vespers is joined to St
Basil's liturgy (-service liturgy): «Господи, воззвах» on 10 — five
idiomela, each twice, «Слава, и ныне» «Рождение ехидново»; the entrance
with the Gospel, the prokeimenon «Изми мя», three readings (Ex 19:10–19,
Job 38:1–23, 42:1–5, Is 50:4–11) with a prokeimenon after the first; the
small litany, the Trisagion; the prokeimenon «Князи людстии», the Apostle (1
Cor 11:23–32), the alleluia with three verses, the composite Gospel (Mt
26:1–20, Jn 13:3–17, Mt 26:21–39, Lk 22:43–45, Mt 26:40–27:2); «Вечери Твоея
тайныя» instead of the Cherubic hymn — twice before the great entrance, the
third time after it with «аллилуиа» thrice; the zadostoinik the irmos
«Странствия Владычня»; «Вечери Твоея тайныя» with «аллилуиа» instead of the
communion verse and of «Да исполнятся»; the dismissal «Иже за
превосходящую благость» (the Hieratikon). The washing of the feet is not
included; the readings (homilies, synaxarion) are left out.

²⁵ Holy Friday (the Triodion, the Typikon, ch. 49). Matins of the Holy
Passion (the Twelve Gospels; sung on Thursday evening): the beginning as on
Thursday of the 5th week, «Аллилуиа» in the 8th tone, the troparion «Егда славнии ученицы», «Слава» and «И ныне» the same; the small litany and the 1st Gospel (Jn
13:31–18:1). Fifteen antiphons, each troparion twice, «Слава» the
theotokion, «И ныне» the same; after every third the small litany with its own exclamation (the
Богослужебные указания), the sessional hymn («Слава» and «И ныне» the
same) and a Gospel (the 2nd to the 6th); the beatitudes with troparia
(tone 4), the small litany, the prokeimenon «Разделиша ризы Моя», the 7th Gospel,
Psalm 50, the 8th; St Cosmas's three-ode canon (odes 5, 8, 9; the irmos twice, the troparia with the refrain «Слава
Тебе, Боже наш, слава Тебе», the katavasia the irmos; no Magnificat),
after ode 5 the litany, the kontakion «Нас ради Распятаго» and the ikos,
after ode 9 the litany; the exapostilarion «Разбойника благоразумнаго»,
«Слава» and «И ныне» the same, the 9th Gospel; the praises, the idiomela on 4 (the
first twice), «Слава», «И ныне», the 10th Gospel; «Слава Тебе, показавшему нам свет» and the doxology read (no «Тебе слава
подобает»), the litany of supplication, the 11th Gospel; the aposticha, the 12th Gospel;
«Благо есть», the Trisagion, the troparion «Искупил ны еси», the augmented
litany, the dismissal «Иже оплевания, и биения» (the Hieratikon). Each Gospel with «И о сподобитися нам» and, by custom, «Слава
страстем Твоим, Господи» before it and «Слава долготерпению Твоему,
Господи» after it. The Royal Hours (the Triodion's «сказание часов»): the
hour's psalms, the troparion, «И ныне» the hour's theotokion; three troparia
with verses, repeated; a prokeimenon, the prophecy, the Apostle, the Gospel
(Mt 27:1–56, Mk 15:1–41, Lk 23:32–49, Jn 18:28–19:37; the 9th hour's
prophecy Jer 11:18–12:15, as on Holy Thursday); the kontakion «Нас ради
Распятаго». The typika: the beatitudes read, «Помяни нас», «Лик небесный»,
the Creed, «Ослаби», the Lord's Prayer, the kontakion, «Господи, помилуй» 40,
«Всесвятая Троице», «Буди имя Господне» thrice, Psalm 33, «Премудрость», «Достойно есть» to
«и Матерь Бога нашего», «Пресвятая Богородице, спаси нас», «Честнейшую»,
the dismissal «Иже нас ради человеков… вольное погребение». No liturgy. Vespers: Psalm 103, the great litany, no
kathisma; «Господи, воззвах» on 6 (the first idiomelon twice), «Слава», «И
ныне»; the entrance with the Gospel, the prokeimenon, the readings (Ex
33:11–23, a prokeimenon, Job 42:12–17, Is 52:13–54:1); a prokeimenon, the
Apostle (1 Cor 1:18–2:2), the alleluia, the composite Gospel (Mt 27:1–38,
Lk 23:39–43, Mt 27:39–54, Jn 19:31–37, Mt 27:55–61); the augmented litany,
«Сподоби, Господи», the litany of supplication; the aposticha; «Ныне
отпущаеши», the Trisagion, «Благообразный Иосиф», «Слава, и ныне»
«Мироносицам женам»; the dismissal «Иже нас ради человеков… вольное
погребение плотию изволивый». The bringing out of the shroud during the troparia is given as a rubric
(a custom, not in the Typikon); the synaxarion and the homilies are left out. Small compline with the
canon «О распятии Господни и на плач Пресвятыя Богородицы»: ²⁶.

²⁶ Holy Saturday (the Triodion, the Typikon, ch. 49). Small compline of Holy
Friday (on Friday evening): the canon «О распятии Господни и на плач
Пресвятыя Богородицы» of Symeon the Logothete (tone 6; the irmos twice, the
troparia with the refrain «Слава Тебе, Боже наш, слава Тебе», «Слава» and «И
ныне» their own, the katavasia the irmos), after ode 6 the kontakion «Нас
ради Распятаго» and the ikos; instead of «Достойно есть» the irmos of ode 9
«Бога человеком невозможно видети»; after the Trisagion the kontakion.
Matins of the burial (sung on Friday evening): the beginning and the
hexapsalm as usual, «Бог Господь», the troparion «Благообразный Иосиф»,
«Слава» «Егда снизшел еси», «И ныне» «Мироносицам женам»; Psalm 118 with the
Lamentations in three stases (each begun and ended by its first stanza),
after the 1st and the 2nd small litanies with their own exclamations; the
Sunday evlogitaria «Ангельский собор», the small litany, the sessional hymn
«Плащаницею чистою»; Psalm 50; the canon «Волною морскою» (the irmos twice,
the troparia with «Слава Тебе, Боже наш, слава Тебе», the katavasia the
irmos; after ode 3 the sessional hymn «Гроб Твой, Спасе», after ode 6 the
kontakion «Бездну заключивый» and the ikos; no «Честнейшую»); «Свят Господь
Бог наш» thrice with its verses (Ps 98:5, 9); the praises, the idiomela on
4, «Слава» «Днешний день тайно», «И ныне» «Преблагословенна еси»; the great
doxology sung, the procession with the shroud at the Trisagion (a rubric);
the troparion «Благообразный» once, the prophecy's troparion «Содержай
концы» (again at «Слава, и ныне»), a prokeimenon, Ezekiel 37:1–14, a
prokeimenon, the Apostle (1 Cor 5:6–8, Gal 3:13–14), the alleluia «Да
воскреснет Бог», the Gospel Mt 27:62–66; the augmented litany and the litany
of supplication, the dismissal «Иже нас ради человеков… вольное погребение»;
at the veneration of the shroud «Приидите, ублажим Иосифа». The 1st, 3rd,
6th and 9th hours «просто», with the troparion and the kontakion of the day;
the typika as on Holy Thursday, but «Господи, помилуй» 12, «Премудрость»,
«Достойно есть» up to «и Матерь Бога нашего», «Пресвятая Богородице, спаси
нас», «Честнейшую» and the small dismissal. The midnight office that of
Saturday (kathisma 9), after the 1st Trisagion the troparion
«Благообразный», after the 2nd the kontakion «Бездну заключивый», «Господи,
помилуй» 12 and the dismissal, without «Помяни, Господи». Vespers with the
liturgy of St Basil: «Господи, воззвах» on 8 (four resurrectional stichera
of the Octoechos, tone 1, and three idiomela of the Triodion, the first
twice), «Слава» «Днешний день», «И ныне» the dogmatic theotokion «Всемирную
славу»; the entrance with the Gospel, no prokeimenon; fifteen readings,
after the 6th the song of Moses (the reader «Поим Господеви», the choir
«Славно бо прославися», at the end the reader alone sings the refrain),
after the 15th the song of the three youths «Господа пойте и превозносите во
вся веки» (the reader sings the last verse «Хвалим, благословим»); «Елицы во
Христа» instead of the Trisagion; the prokeimenon «Вся земля», the Apostle
(Rom 6:3–11), «Воскресни, Боже» with its verses instead of the alleluia, the
Gospel (Mt 28:1–20); «Да молчит всякая плоть» instead of the Cherubic hymn
(before the great entrance up to «в снедь верным», after it from «Предходят
же Сему»), «Не рыдай Мене, Мати» instead of «Достойно», the communion verse
«Воста, яко спя, Господь». Left out: the synaxarion, the homilies, the
blessing of the loaves and wine, the prayer for peace in the Holy Land. The
order is checked against the Богослужебные указания; the liturgy's dismissal
is the usual one, without «Воскресый из мертвых».

²⁷ The weekday vespers of Great Lent and the Liturgy of the Presanctified
Gifts (the Triodion, the Horologion, the Hieratikon, the Typikon, ch. 49).
Vespers on Monday, Tuesday and Thursday evenings (the vespers of Tuesday,
Wednesday and Friday): the 18th kathisma (in the 5th week the 10th, the
19th); «Lord, I have cried» on 6 with prosomoia of the Triodion and the
Menaion (for Wednesday and Friday «Now and ever» the Menaion's
cross-theotokion, BU, 26 February 2026); the prokeimena and readings (Genesis, Proverbs); the aposticha: the
idiomelon twice, the martyricon, the Triodion's theotokion; the troparia
«Rejoice, O Virgin Theotokos», «O Baptist of Christ», «Pray for us», «Beneath
thy compassion»; «O Heavenly King, confirm the faith», the prayer of St
Ephrem with 16 prostrations, «O All-holy Trinity», Psalms 33 and 144. The
Presanctified on Wednesday and Friday of the 1st to 6th weeks and Thursday of
the 5th: three stases of the kathisma with small litanies (the exclamations
of lamp prayers 1–3); «Lord, I have cried» on 10: the idiomelon twice, the
martyricon, prosomoia of the Triodion and the next day's Menaion (on Friday
four martyrica of the Octoechos, «Glory» the saint's or the tone's
«for the departed», «Now and ever» the dogmatikon; with the saint's own
«Glory» on Wednesday, «Now and ever» is the minor theotokion in the tone of
the «Glory»), the Triodion's own stichera on Fridays of the 1st, 5th and 6th
weeks; lamp prayers 1–3 said secretly during the litanies, the prayer of St
Ephrem after «Now the powers of heaven»; «The Light of Christ»,
«Let my prayer arise», the litany for those preparing for illumination from
Wednesday of the Week of the Cross, «Now the powers of heaven», the
communion verse «O taste and see», the dismissal with St Gregory the
Dialogist. On Wednesday of the 5th week, kathisma 7 and «Lord, I have cried»
on 30: from «The sinners shall fall» the idiomelon twice, the martyricon and
three prosomoia of the Triodion, from «Flight hath failed me» the
alphabetical stichera of St Andrew of Crete with their own verses, «Glory»
«О неизреченнаго Твоего благоутробия», «Now and ever» «О неизреченнаго
снисхождения» (BU, 25 March 2026). A second (Russian) commemoration with the
doxology or polyeleos sign is not kept on Lenten weekdays: the ordinary
service (St Alexis on 12 February «may be moved to Saturday», St Cyril on 14
February; BU, 25 and 27 February, 24 and 30 March 2026); so is a service
the Menaion prints with great vespers but the Typikon gives no sign (St
George of Vladimir, 4 February). A parental Saturday displaces a saint
without the polyeleos, and the Presanctified before it is the ordinary one.
The afterfeast of the Meeting is not sung in the Fast: of the Menaion's
«feast 3 and the saint's 3» (3–6 February) only the saint's are taken; a
«Glory» without a theotokion takes the minor theotokion in its tone, and
with neither the minor theotokion in the tone of the last sticheron (except
on Wednesday and Friday); the Menaion's appendix services only in their own
churches.
The Typika before the Presanctified end
with the dismissal, without «Blessed be the name of the Lord».


Sunday-evening Vespers in Lent (Cheesefare Sunday and Sundays 1–5) are
dated by the Monday. Sources: the Triodion and the model in the Богослужебные
указания 2026 (February 22). No kathisma. «Lord, I have cried» on 10: four
penitential stichera of the Octoechos (the first two of the Sunday-evening
aposticha and of Monday matins'), three of the Triodion, three of the
Menaion; «Glory… Now and ever» of the Menaion. Entrance with the censer and
the great prokeimenon: «Turn not away Thy face» on Cheesefare Sunday and
Sundays 2 and 4, «Thou hast given an inheritance» on Sundays 1, 3 and 5. No
augmented litany. Aposticha: the Triodion's idiomelon twice and the
martyricon, «Glory… Now and ever» its theotokion (with a «Glory» in the
Menaion, that and the Menaion's theotokion). Then the troparia «Rejoice, O
Virgin Theotokos» with prostrations, «Lord, have mercy» 40 times, the prayer
of St Ephrem with three prostrations and the dismissal. The rite of
forgiveness is not included. Re-import for the aposticha theotokia and the
Cheesefare Sunday service.
²⁸ Bridegroom Matins (Triodion, Typikon ch. 49). Select Holy Monday,
Tuesday or Wednesday even when the service takes place the evening before.
“Behold, the Bridegroom comes” is sung three times. The kathismata and
Gospel are 4–6 and Mt 21:18–43 on Monday, 9–11 and Mt 22:15–23:39
on Tuesday, 14–16 and Jn 12:17–50 on Wednesday. Each kathisma has its
sessional hymn. Psalm 50 and “O God, save Thy people” follow the Gospel.
St Cosmas’s canon begins with ode 1 on Monday and ode 3 on Wednesday.
On Tuesday the little litany, kontakion and ikos precede the two odes.
All three days have odes 8 and 9 without the Magnificat, “Thy bridal chamber”
three times and four stichera at the praises. Kassia’s hymn ends Wednesday’s
aposticha. With `-typikon` the synaxarion is read and the troparia of each
ode are repeated to make twelve. Gospel commentaries, patristic homilies
and coincidence with the Annunciation are not included.

⁶ By the Horologion: Pss 50, 69 and 101 (so in the Moscow 1980 Horologion),
«Слава в вышних», «Сподоби, Господи», the Creed, the Octoechos canon of
supplication to the Theotokos (Typikon ch. 9) with «Пресвятая Богородице,
спаси нас» and the sessional hymn after the 6th ode, «Достойно есть», the
Trisagion; the troparia by the weekday and the church (ch. 52); on Friday
evening «Апостоли, мученицы», «Помяни, Господи», «Яко начатки»; on Saturday
evening the kontakion of the tone; a saint with a sign — his kontakion; a
forefeast or afterfeast — the feast's kontakion. Not served before a vigil.

⁷ By the Horologion; St Basil's prayers from 22 September to Palm Sunday; the
litany «Помолимся о великом господине» after the dismissal. Not served after
an all-night vigil. The prayer to the Trinity «Всемогущая и животворящая» (on
Sunday) is given by its first words only, as in the Horologion.

In Holy Week (Typikon, ch. 49), on Monday, Tuesday and Wednesday, the Lenten
midnight office «вся с поклоны»: 3 bows at the first Trisagion, at «O come,
let us worship», at each «Glory» of kathisma 17, at the Trisagion after the
Creed; after «Боже, ущедри ны» the prayer of St Ephrem with 3 great and 12
small bows, then «Владыко Боже Отче Вседержителю», 3 bows again at «O come»
and at the second Trisagion; no prayers of St Basil (they end at Palm Sunday).
On Thursday and Friday the same weekday office without the bows («упраждняются
совершенно в церкви бываемыя поклоны»; «в соборных же храмах и мирских поют в
церквах»), with the dismissals «Иже за превосходящую благость» and «Иже
оплевания». On Thursday, Friday and Saturday it opens with the note
«Полунощницу поем в келлиях. В соборных же храмах и мирских поют в церквах»
(ch. 49; BU of 6 April 2018). On Palm Sunday and on the Annunciation from Tuesday to Thursday,
none after the vigil. Holy Saturday: ²⁶. The Annunciation on Holy Monday: none
after the vigil on Palm Sunday evening; on Holy Friday the usual office of the
day; on Holy Saturday the office of Holy Saturday with the feast's troparion
and kontakion at «Glory… Both now» (like compline: «кондак дне: Слава, и ныне,
праздника», ch. 48).

On the weekdays of Great Lent the same office «вся с поклоны», with the
prayers of St Basil. On Monday of the first week «без поклонов: точию по
Честнейшую херувим, г поклоны великия, с молитвою Господи и Владыко живота
моего». On the day of the Great Canon (Thursday of the 5th week, Tuesday when
transferred) «в келлиах без поклонов». The Saturdays and Sundays of Lent have
the usual Saturday and Sunday offices; none after a vigil (the Annunciation, a
church's feast). Saints with the polyeleos: ³¹. Lazarus Saturday: the Saturday
office (kathisma 9), the troparion «Общее воскресение» after the first
Trisagion, the kontakion «Всех радость Христос» after the second, «Lord, have
mercy» 12 times and the dismissal, without «Помяни, Господи» (Typikon, ch. 49).

### Triodion and Pentecostarion

| Period | Vespers | Compline | Midnight<br>Office | Matins | Hours | Typika | Liturgy |
|---|---|---|---|---|---|---|---|
| Preparatory weeks (Publican and Pharisee … Cheesefare) | ✅ ⁹ | ✅ ⁹ | ✅ ⁹ | ⚠️ ⁹ ¹⁷ | ✅ ¹⁷ ¹⁹ | ✅ ²⁰ | ⚠️ ¹⁶ |
| Great Lent, weekdays | ⚠️ ²⁷ | ⚠️ great ¹⁴ | ✅ ⁷ | ⚠️ ¹⁸ | ✅ ¹⁹ | ✅ ²⁰ | ⚠️ Presanctified ²⁷ (Wed, Fri; Thu of the 5th week) |
| Great Lent, Saturdays and Sundays (St Basil's liturgy on Sundays) | ✅ ¹⁷ | ❌ | ✅ ⁷ | ⚠️ Sundays, Saturdays ¹⁷ | ✅ ¹⁷ | ❌ | ✅ ¹⁷ |
| First and Second Finding of the Head of St John the Baptist and the Forty Martyrs of Sebaste in Lent | ⚠️ ³¹ | ⚠️ ³¹ | ✅ ³¹ | ⚠️ ³¹ | ✅ ³¹ | ✅ ³¹ | ⚠️ ³¹ |
| Annunciation — Mark chapters | ⚠️ ³² | ⚠️ ³² | ⚠️ ³² | ⚠️ ³² | ✅ ³² | ⚠️ ³² | ⚠️ ³² |
| Lazarus Saturday | ✅ ¹⁷ | ✅ ¹⁴ | ✅ ⁷ | ✅ ¹⁷ | ✅ ²¹ | — | ✅ ²¹ |
| Palm Sunday | ✅ ²¹ | — (vigil) ¹⁴ | — (vigil) ⁷ | ✅ ²¹ | ✅ ²¹ | — | ✅ ²¹ |
| Holy Week: Monday to Wednesday | ✅ ²⁰ | ✅ ¹⁴ | ✅ ⁷ | ✅ ²⁸ | ✅ ¹⁹ | ✅ ²⁰ | ✅ Presanctified ²⁰ |
| Holy Thursday | ✅ ²⁴ (with the liturgy) | ✅ ¹⁴ | ✅ ⁷ | ✅ ²⁴ | ✅ ²⁴ | ✅ ²⁴ | ✅ ²⁴ |
| Holy Friday | ✅ ²⁵ | ✅ ¹⁴ (on Thursday evening) | ✅ ⁷ | ✅ ²⁵ (Twelve Gospels) | ✅ Royal ²⁵ | ✅ ²⁵ | — (not served) |
| Holy Saturday | ✅ ²⁶ (with the liturgy) | ✅ ²⁶ (on Friday evening) | ✅ ²⁶ | ✅ ²⁶ (the burial) | ✅ ²⁶ | ✅ ²⁶ | ✅ ²⁶ |
| Pascha and Bright Week (Paschal hours) | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ | ✅ ²⁹ |
| Thomas Sunday (Antipascha) | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ | ✅ ³⁰ |
| Sundays from the Myrrhbearers through the Blind Man | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ | ✅ ³³ |
| Weekday services after Thomas Sunday until the leave-taking of Pascha | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Mid-Pentecost | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Leave-taking of Pascha | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ | ✅ ³⁴ |
| Forefeast of the Ascension | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Ascension | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Afterfeast and leave-taking of the Ascension | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Sunday of the Fathers of the First Ecumenical Council | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Weekday services between Ascension and Trinity Saturday | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ | ✅ ³⁵ |
| Trinity Saturday | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ⁴ |
| Pentecost | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ |
| Afterfeast and leave-taking of Pentecost | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ | ✅ ³⁶ |
| All Saints Sunday | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ | ✅ ³⁷ |
| Sunday of All Saints of the Russian Land | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ | ✅ ³⁸ |

²⁹ **Pascha and Bright Week.** Use Pascha Sunday’s date for the midnight
office with the Great Saturday canon, Paschal Matins with St John Chrysostom’s
homily, the hours and the liturgy. Compline and, from Monday, the midnight
office use the Paschal hours. Typika includes the readings for the day.
Bright Friday includes the Life-giving Spring. Select the actual evening date
for vespers throughout this week. Pascha evening includes John 20:19–25.
On Thursday the eight verses are divided equally between the resurrectional
stichera and those of the Spring, repeating the first of the latter. The
Pentecostarion prints more hymns than the eight verses specified. Saturday
evening begins Thomas Sunday. Use `-typikon` for twelve troparia per ode with the
biblical canticles at midnight. For the Annunciation see ³². The Artos rite: the prayers of the Euchologion (ch. 7, 8), the rubrics of
parish practice (BU of 12 and 18 April 2026). On Pascha, after the prayer
behind the ambo, the artos is laid on an analogion on the solea before the
royal doors and censed, «Let us pray to the Lord», the prayer for its
blessing and the sprinkling with holy water («Благословляется и освящается
артос сей», thrice); the analogion stands before the icon of the Saviour
all Bright Week. On Bright Saturday, after the prayer behind the ambo, the
prayer for its breaking; it is distributed at the end of the Liturgy, at
the kissing of the Cross. After building, run
`var/liturgy-admin import -v` (the Euchologion's prayers). On Bright Friday, after
the dismissal of the Liturgy, the lesser blessing of water follows the
«Последование малаго освящения воды в пяток Светлыя седмицы» from the
appendix of the «Богослужебные указания на 2014 год» (pp. 896–910):
«Blessed is our God», «Christ is risen» with verses, «К Богородице
прилежно» and the hypakoe, the troparia «Еже радуйся» (tone 6), the Apostle
(Heb., zach. 306) and Gospel (Jn., zach. 14), the litany with petitions for
the water, the prayer «Великий в совете», the head-bowing prayer, the
blessing of the water with the Cross, the sprinkling, the procession outside
the church, the litany of fervent supplication, the prayer «Владыко
многомилостиве» and the Paschal dismissal. Texts: `small-water-bright-friday.hip`
(the scan put into HIP) in `BU_DIR`, addresses in `data/bu/units.yaml`;
without `BU_DIR` they are not imported.

³⁰ **Thomas Sunday (Antipascha).** Use Bright Saturday’s date (2027-05-08) for vigil Vespers
and Sunday’s date (2027-05-09) for Matins and the daytime services.
Sunday evening Vespers uses Monday’s Menaion. At Small Compline Joseph’s
three odes replace odes 1, 8 and 9 of the Theotokos canon. After rebuilding,
run `var/liturgy-admin import -v` again to load the new Pentecostarion texts.

³³ **Sundays 3–6 of Pascha.** Use the Sunday date for both Great Vespers
and Matins. In 2027 the dates are May 16, 23, 30 and June 6. The Samaritan
Woman service includes Mid-Pentecost. Compline on the last two Sundays
includes the available stichera and canons of the saint.

A saint with a polyeleos or vigil on these Sundays is combined with the
Sunday service by the Typikon (April 23, 4th Mark chapter; May 8, 2nd)
and the Liturgical Instructions for June 2, 2024. In 2027 this applies to
May 23 (St Simon the Zealot) and June 6 (St Nikita the Stylite), in 2029 to
May 6 (St George on the Sunday of the Samaritan Woman). The Mid-Pentecost
service is then omitted. "Lord, I have cried" has 3 resurrection stichera,
3 of the Triodion and 4 of the saint, "Glory" of the Triodion and "Now
and ever" the dogmatikon, followed by the saint's readings. The litiya
has the saint's stichera, "Now and ever" of the Triodion. The aposticha
have "Glory" of the saint and the Triodion's doxastikon instead of "The day
of Resurrection". At the blessing of loaves "Rejoice, O Virgin" is sung
three times; for a vigil saint twice, followed by the saint's troparion.
Matins has the polyeleos and magnification and the saint's sessional hymns
after the hypakoe. The canon of Pascha is sung on 6, the saint's on 4 and
the Triodion's on 4. After Ode 3 come the saint's kontakion, ikos and
sessional hymn, after Ode 6 the Triodion's kontakion. "More honourable"
is not sung. The Praises have 4 resurrection stichera and 4 of the saint.
The Hours alternate the kontakia of the Triodion and the saint. The
Liturgy has beatitudes of the tone, of the Triodion (Ode 3) and of the
saint (Ode 6). The prokeimenon, alleluia, readings and communion verse are
those of the Sunday and the saint. Patronal feasts are pending. After
rebuilding, run `var/liturgy-admin import -v`.

³⁴ **Weekdays after Thomas Sunday.** Use the date of the coming liturgical
day for Vespers. The first Monday in 2027 is May 10. Thomas Sunday evening
can also be selected by the Sunday date. Mid-Pentecost falls on May 26,
its leave-taking on June 2 and the leave-taking of Pascha on June 9.
The latter includes the Ascension forefeast canon at Matins.

A saint with a polyeleos or vigil on a weekday (Monday to Friday) is
combined with the Triodion by the Typikon (ch. 50) and the Liturgical
Instructions. In 2027 this applies to May 13 (St James), May 21 (St John
the Theologian, vigil), June 3 (Sts Constantine and Helen) and June 7
(finding of the Forerunner's head). Great Vespers has 3 Triodion stichera
and 5 of the saint, the readings of the saint and, at a vigil, the litiya.
Matins sings the saint's sessional hymns with the Triodion's at "Glory, now
and ever", the Triodion canon on 6 and the saint's on 8, and the Paschal
katavasia. The Praises have 3 aposticha of the day and 3 of the saint.
The Hours alternate the kontakia. The Liturgy adds the saint's beatitudes,
prokeimenon, alleluia, readings and communion verse. No Compline or
Midnight Office is served before a vigil. Sundays: see note ³³.

On a Saturday the saint is combined with the Triodion by the Typikon
(ch. 50, "On the Saturdays of Pentecost") and the Liturgical Instructions
of 2020–2023. In 2027 this applies to May 22 (translation of the relics of
St Nicholas). "Lord, I have cried" has 8 stichera, 4 of the Triodion and 4
of the saint, "Glory" of the saint and "Now and ever" the dogmatikon of
the tone. The aposticha are the Triodion's resurrection stichera with the
Sunday verses, "Glory" of the saint and "Now and ever" of the Triodion.
At the blessing of loaves the saint's troparion is sung twice, then
"Rejoice, O Virgin". At Matins the sessional hymns after the kathismata
come only from the Triodion. After the polyeleos come the saint's sessional
hymns, "Now and ever" the Triodion's. The Praises have 3 Triodion stichera
and 3 of the saint. The beatitudes have the Triodion ode and the saint's
Ode 6. The dismissal theotokion on Saturday follows the current tone. A
second saint of the day (May 21, 2022, St Arsenius) is not included.

On Mid-Pentecost and its leave-taking the saint is combined with the feast
by the Typikon (April 23, 5th Mark chapter; May 8, 3rd) and the Liturgical
Instructions for May 21, 2025. In 2026 this applies to May 6 (St George on
Mid-Pentecost) and May 13 (St James on the leave-taking). A vigil is
served for a saint with the Typikon's vigil sign whose Menaion service has
litiya stichera; otherwise the service is a polyeleos. This applies to all
saints of the Pentecostarion. "Lord, I have cried" has 3 stichera of the
feast and 3 of the saint (4 and 4 at a vigil), "Glory" of the saint and
"Now and ever" of the feast. The feast's readings (not on the
leave-taking) are followed by the saint's. The aposticha are the feast's
with their own verses. Matins has the feast's sessional hymns, the
polyeleos and the saint's sessional hymns. "Now and ever" after the
polyeleos is the Triodion's sessional hymn, at a vigil the Menaion
theotokion. The first canon of the feast is sung on 6, the saint's on 4
(at a vigil on 4 and 6) and the second canon of the feast on 4, with the
feast's katavasia. After Ode 3 come the
saint's kontakion and sessional hymn, after Ode 6 the feast's kontakion.
"More honourable" is not sung. The Praises have 3 stichera of the feast
and 3 of the saint. The beatitudes have the feast's first canon (Ode 3,
on the leave-taking Ode 9) and the saint's Ode 6. Patronal feasts and
second services ("11p") are pending.
After rebuilding, run `var/liturgy-admin import -v`.

³⁵ **Ascension and its afterfeast.** In 2027 the forefeast canon is sung
at Matins on June 9, the leave-taking of Pascha. The Ninth Hour that day
begins with the Trisagion. Use June 10 for the Ascension vigil and June 11
for Vespers with the great prokeimenon. The Sunday of the Fathers falls
on June 13. The leave-taking on June 18 omits the Old Testament readings
and the polyeleos and uses the daily Epistle and Gospel. Weekdays include
the ordinary Menaion service. Special combinations with polyeleos and
patronal feasts are pending.

³⁶ **Trinity Saturday and Pentecost.** In 2027 choose June 19 for Trinity
Saturday. In Typikon mode the memorial service follows the dismissal of
Vespers. Use June 20 for the Pentecost vigil and June 21, the Day of the
Holy Spirit, for Kneeling Vespers celebrated on Sunday after the Liturgy.
The seven prayers form three groups. Compline includes the canon to the
Holy Spirit. On June 26 the leave-taking omits the entrance and readings
at Vespers and the polyeleos and Gospel at Matins. The Liturgy uses the
daily readings. Special combinations with polyeleos and patronal feasts
are pending. After rebuilding, run `var/liturgy-admin import -v`.

³⁷ **All Saints Sunday.** Use 7 June 2026 or 27 June 2027 for both the
vigil and Sunday services. The Sunday Matins Gospel cycle restarts here.
The standard vigil order is supported. The order without a vigil and the
patronal order for churches dedicated to All Saints are not yet available.

³⁸ **Second Sunday after Pentecost.** Use 14 June 2026 or 4 July 2027
for the vigil and Sunday services. The order follows the June Menaion,
with readings for the saints from the [liturgical directions](https://patriarchia.ru/bu/2026-06-14).
The standard Sunday order excludes Little Vespers, the separate moleben
and the patronal variant.

³¹ **Polyeleos in Lent.** The Julian dates are 24 February and 9 March.
Use `-date 2026-03-09 -service matins` for the Finding and
`-date 2027-03-22 -service liturgy` for the Presanctified on the feast of
the Forty Martyrs. In 2028 their service moves to 21 March.

For the Martyrs the Gospel is Matthew §50 per Typikon ch. 48 (the Menaion
gives §80). When the Finding falls on Tuesday through Friday of week one,
the selected option is St Theodore’s Saturday. Combined canons on special
Saturdays and Sundays are partially supported. The day the service leaves
takes the service of the day that receives it: in week one the Saturday’s
saint (BU, 9 March 2022), on Wednesday of the Cross and the Thursday of the
Great Canon the Tuesday’s, at compline (BU, 22 March 2017 and 2018). After rebuilding, run `var/liturgy-admin import -v`.

³² **Annunciation Mark chapters.** After rebuilding, run `var/liturgy-admin import -v`.
Use `-service mark_chapters` for the applicable Church Slavonic rubrics
of Typikon ch. 48 for March 24–26 Julian, or `-service mark_chapters_all`
for the entire section. The civil dates 2026-04-07 and 1991-04-07 give Holy
Tuesday and Kyriopascha respectively. The Hours and Liturgy were tested
for all 35 possible dates relative to Pascha. On Kyriopascha the festal
Matins Gospel follows ode six. On Bright Monday through Wednesday it precedes
the canon.

On the eve of the feast on a Lenten Tuesday, Wednesday or Friday, Vespers
are served without a kathisma or the Presanctified. On a Monday of weeks
4–6, Great Vespers with the litiya are served on Sunday evening. For a
Thursday feast, Wednesday's Presanctified takes the feast's stichera and
three readings. The feast's own Vespers on Lenten weekdays, Holy Monday to
Wednesday and Great Friday are joined to its Liturgy, so `-service vespers`
prints that Liturgy. On Great Thursday and Saturday Vespers are joined to
St Basil's Liturgy, and the program refers to it (`-service liturgy`).
With the feast on Holy Saturday, Great Friday's Vespers with the bringing
out of the Shroud take it in: at «Lord, I have cried» six stichera of the
Triodion and four of the feast («Совет превечный» twice), «Glory» the
Triodion's, «Both now» «Послан бысть»; the feast's five readings after the
Triodion's; at the aposticha «Glory» the feast's, «Both now» the Triodion's;
the feast's troparion, «Glory, both now» «Благообразный Иосиф» (ch. 48; BU of
6 April 2018).
Holy Monday to Wednesday have the festal Matins with the Triodion's
sessional hymns, kontakion and triodes. Great Thursday has the feast's
polyeleos Matins without kathismata, its canon joined with the day's.
On Great Friday the feast's prokeimenon and Gospel follow the seventh
Passion Gospel, and its canon is joined with the triode. On Great Saturday
the feast's polyeleos and Gospel follow the Lamentations, and its stichera
join the day's at the praises. The leave-taking on
March 26 (the Synaxis of the Archangel Gabriel) has Alleluia Matins on Lenten
weekdays. In week 5 the forefeast and the Great Canon move as the Typikon
directs. With the forefeast on Monday, Sunday-evening Vespers are the usual
ones (²⁷) with «Glory… Now and ever» of the forefeast and «Языка, егоже не
ведяше» at the aposticha; with the leave-taking on Monday, «Lord, I have
cried» has three stichera of the Triodion, four of the feast and three of the
Archangel, and «Glory… Now and ever» is the feast's there and at the
aposticha. The leave-taking on Wednesday of the Cross week (the Mark chapter
«Во вторник вечера»): the feast's canon with its irmos, the Cross's and the
triodes, the triode's irmos after them. After ode 3 the feast's kontakion and
ikos, the Triodion's sessional hymn and the feast's; after ode 6 the Cross's
kontakion and ikos. The photagogikon alone; at the praises the Cross's
stichera of Tuesday evening on 4, «Glory… Now and ever» of the feast; the
aposticha of the Triodion. The Archangel is moved. Friday has no chapter of
its own: the same service, with the Cross's stichera of Thursday evening. The
leave-taking on Thursday of week 5 (the feast on Wednesday, the Great Canon on
Tuesday) is as on Monday, with the apostles' triodes; after kathismata 2 and 3
the apostles' sessional hymns of the Great Canon («Светила богозрачная»,
«Апостольская двоенадесятице») with their theotokion. Compline: on the eve of
the feast Great Compline with the litiya; the evening of March 23 the usual
Great Compline. The 23rd's saint moved to the 24th is read at that day's
Compline after the canon of the Theotokos. If the feast or its leave-taking
falls on a Saturday with a four-ode canon of the Triodion (the 3rd, the 4th,
the Akathist), that canon is read «напреди, в четверток на повечерии»: after
the canon of the Theotokos, or, with the feast on Friday, at the Great
Compline of its eve before the litiya. Not implemented: Compline on Friday
evening before March 24 to 26 (but the forefeast on the Akathist Saturday),
the Sunday-evening
Small Compline before March 26 with the feast on Sunday («без поклонов… на
немже глаголем канон рядовый минеи»), and the
Archangel at Compline with the leave-taking on Wednesday of the Cross week.
On the evening of the feast in Holy Week (before March 26): on Holy Monday,
Great Compline with the triode, the bows only «по Слава в вышних, 3 поклоны:
на тристом 3 поклоны», the prayer of St Ephrem with its bows and 3 at the
last Trisagion, no prostration after the irmos; on Tuesday, Small Compline
without the bows, with the triode; on Wednesday «по предписанному», as on
any Wednesday evening; on Palm Sunday the Typikon changes nothing; on Holy Thursday «повечерие поем
малое, с трипеснцем. По тристом кондак дне: Слава, и ныне, праздника» (dated
Holy Friday).
The
import of the Menaion for March 26 no longer reads the Archangel's kontakion
as troparia of ode 6. Re-import to apply the fix.

### Still to do outside the calendar

| Item | Status |
|---|---|
| A Menaion canon at compline (forefeasts, a saint's service moved to compline) | ⚠️ with the transfers of the Annunciation ³² |
| Irmologion: the irmoi by tone (to complete the irmoi cited by their first words); the 9th-ode refrains in the afterfeast and on the apodosis | ✅ |
| Psalter in the Triodion: Meatfare and Cheesefare weeks, Great Lent, its 5th week, Holy Week («Устав о Псалтири») | ⚠️ the Meatfare and Cheesefare weeks ⁹; the kathismata of matins on the weekdays of Great Lent (the 5th week too) ¹⁸; hours ¹⁹ and vespers ²⁷, including Holy Monday through Wednesday ²⁰ |
| Liturgy of St Basil | ⚠️ by the Hieratikon: its own secret prayers (of the catechumens, the faithful, the offertory, the anaphora, before the Lord's Prayer, of the bowing of heads, of thanksgiving, of the consumption), the words of institution «Даде святым Своим учеником…», the consecration «Хлеб убо сей…», «Чашу же сию…», «О Тебе радуется» (a feast's zadostoinik on the feast), St Basil's dismissal (typed in: the orthlib Hieratikon lacks it). Served on 1 January, on the Nativity and the Theophany on Sunday and Monday, and on their weekday eves (with vespers). Holy Thursday: ²⁴; Holy Saturday: ²⁶. |
| Presanctified Liturgy | ⚠️ Great Lent ²⁷ and Holy Monday through Wednesday ²⁰ |
| Patronal feast (`temple_feast`): vigil «аще храм» | ❌ (the flag is available to the rules) |
| Litiya with the temple's stichera at the Sunday vigil (`-typikon`) | ✅ Requires `-temple` and a temple sticheron in the corpus. The feast’s own litiya takes precedence. |
| Dismissal of an afterfeast of the Lord on Sunday («Воскресый из мертвых» + the feast's) | ⚠️ only «Воскресый из мертвых» |
| Beatitudes from two canons: the second ode from the saint's canon («блаженна праздника, песнь з-я и и-я… и стыя песнь з-я», 24 November; «канона праздника песнь г: и стаго, песнь з», 1 and 10 January) | ⚠️ taken from the day's first canon (`internal/orthlib/liturgy_resolve.go`): the saint's canon number is not resolved yet |
| English texts | ⚠️ fixed texts from Hapgood's Service Book (I. F. Hapgood), the psalms and the psalm verses (antiphons, prokeimena, alleluias, communion verses, verses of the aposticha and of the magnifications) from the Coverdale Psalter for Orthodox Worship: a verse is found by its Slavonic words, as in German, and `data/english/coverdale-verses.yaml` numbers the verses, which the edition does not (and has the parts of verses whose clauses do not match); the songs of Luke are from the KJV, those of Habakkuk and Isaiah from Brenton; what they lack typed in the project; troparia and kontakia of the Menaion and a little of vespers and matins from the Menaion tr. Isaac E. Lambertsen; the Apostle and the Gospel with their announcements «The reading from…» and the New Testament readings of the Royal Hours from the King James Version (public domain) as the Ponomar checkout has it (`languages/en/bible/kjv`, the Orthodox verse numbering), cleaned of Ponomar's marks and corrected by `data/english/kjv.yaml`: the presbyters of the Church are «presbyters», the elders of the Jews «elders»; the liturgical incipits («At that time,», «In those days,», «Brethren,», «The Lord said unto his disciples:»…) are joined to the first verse by rules (`internal/english/kjv.go`: «And», «But», «Now» dropped, «he» → «Jesus» where the Slavonic names Him) or by hand (`data/english/incipits.yaml`); the import writes the incipits still to write to `var/bible/incipits-todo-en.yaml` (none now); the Old Testament readings of vespers, of the sixth hour and of the Royal Hours from Lambertsen's Menaion, and what it lacks (the Triodion) from Brenton's English Septuagint (L. C. L. Brenton, 1851, public domain, `languages/en/bible/brenton` of the Ponomar checkout): `data/english/paremias.yaml` tells which is which, and readings with the same Slavonic words share one translation; the rest falls back to Slavonic |
| Church Slavonic in the civil script (`cu-civil`) | ✅ every text, with stress: where the st-sergius.org civil-script editions (Menaion, Octoechos, Triodia) have the text it is taken from them, with their capitals and punctuation, the stress carried over from the Slavonic (about 38 %); the rest is converted (`internal/civil`: titla expanded by a dictionary learned from those editions, archaic letters replaced, stress kept) |
| German texts | ⚠️ 381 OBKD texts, 288 texts of the hours (daily, Lenten and Royal) from orthodoxer-gottesdienst.de and the booklet `3u6-Stunde.pdf` (also not in the project: cut out of local copies at import), 151 from Maltzew and 4740 psalm verses (some 80–90 % of vespers and the liturgy in German, 60 % of compline; the propers in part: 5852 texts taken by a program from the scans of Maltzew's bilingual Octoechos, Triodion, Menologion and other books, `data/texts/de-maltzew-*-ocr.yaml`): fixed texts of vespers, compline and the liturgy from the OBKD service books (liturgie.obkd.de): not stored in the project, the importer cuts them out of the local PDFs by their first and last words (`data/german/units.yaml`); the variable parts of the liturgy the OBKD books lack (the weekday and afterfeast entrance hymn «Kommet, lasset uns anbeten», Sunday and weekday troparia, kontakia and prokeimena, communion verses, the Great Feasts, Lenten prokeimena and communion verses) from Maltzew 1911 (public domain, `data/german/maltzew.yaml`); the psalm verses (antiphons, prokeimena, alleluias, communion verses, aposticha verses) take the same translation where the same Slavonic already has German (antiphon refrains, «Glory… now and ever»), else Luther's psalter verse found by its Slavonic words (`internal/german/psalms.go`: LXX → Hebrew numbering, superscriptions, verses divided otherwise; a partial verse is cut at the nearest clause boundary; the songs of Luke, Habakkuk and Isaiah from Luther too); the rest falls back to Slavonic; the Apostle and the Gospel with their announcements «Lesung aus…» from the Lutherbibel 1912 (public domain, `var/bible/deu1912_usfm.zip`), corrected where it departs from the Orthodox reading of the New Testament (`data/german/luther.yaml`: Luke 1:28 «Begnadete», Rom 3:28 without «allein», «erstgeborenen Sohn», Matt 5:22 «ohne Ursache», 1 John 5:7–8 with the heavenly witnesses, «Überlieferungen», «Presbyter», «Kirche» for «Gemeinde», «Herr» for «HERR»); the liturgical incipits («In jener Zeit», «In jenen Tagen», «Brüder,», «Der Herr sprach zu seinen Jüngern:»…), taken from the Slavonic beginning of the reading, are joined to the first verse by rules (`internal/german/incipit.go`: «In jener Zeit ging Jesus…», «In jener Zeit, da Jesus…», the verse's own address dropped); where the rules are not sure, by hand (`data/german/incipits.yaml`), and until then the reading starts with Luther's verse; the import writes the incipits still to write to `var/bible/incipits-todo.yaml` (none now) |

## Layout

`calendar/` (Julian dates, paschalion, day context), `internal/hip`
(HIP → Unicode), `internal/orthlib` (import), `internal/corpus` (storage),
`internal/liturgy` (rules → plan → tree → mode → HTML), `data/` (templates,
rules, i18n, import manifest).

## License

GNU Affero General Public License v3.0 — see [LICENSE](LICENSE).

The table of Saturday/Sunday ordinary readings in `calendar/lectionary_weekend.go`
is generated from A. A. Andreev's tables as encoded in the
[Ponomar](https://github.com/typiconman/ponomar) project (GPLv3); the table of
ordinary readings (`lectionary.tsv`) is read from a Ponomar checkout at import.
The bounds of the pericopes come from the rubrics of the Apostol and the Gospel
themselves («Конец…», «Преступи…», «Чти…»); the German and English verses a
reading divides are cut in `data/german/incipits.yaml` and
`data/english/incipits.yaml` (`cuts`).

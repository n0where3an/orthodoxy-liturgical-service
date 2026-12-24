package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestPaschaTexts(t *testing.T) {
	units, w, err := ImportPascha(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(w) > 0 {
		t.Fatal(w)
	}
	texts := map[string]string{}
	for _, u := range units {
		k := strings.TrimPrefix(u.ID, "tc.pascha.")
		if texts[k] != "" || strings.TrimSpace(u.Body) == "" {
			t.Errorf("duplicate or empty %s", u.ID)
		}
		texts[k] = hip.PlainString(u.Body)
	}
	for k, start := range map[string]string{
		"tp.sat_trinity.canon.ode.2.irmos": "видите видите", "tp.sat_trinity.canon.ode.6.troparion.5": "от века яже",
		"tp.sat_trinity.canon.ode.9.glory": "единый", "tp.sat_trinity.lic.4": "от века мертвых",
		"all_saints.lic.1": "дховнии ветии", "all_saints.troparion": "иже во всем мире",
		"all_saints.ode.6.troparion.4": "мтрь всеистинную", "all_saints.prok": "дивен бг",
		"pentecost.ode.9.second_irmos": "радуйся црице", "pentecost.reading.1": "рече гдсь к моисею",
		"pentecost.antiphon.1.2": "нбса поведают славу бжию, творение", "pentecost.response.2": "спаси ны утешителю",
		"spirit.prayer.1": "пречисте, нескверне", "spirit.prayer.7": "бже великий и вышний",
		"spirit.compline.ode.9.troparion.4": "невесто", "w8.thu.aposticha.1": "дх всестый",
		"w8.fri.aposticha.end": "егда дха твоего",
		"ascension.reading.3":  "тако глаголет гдсь: се день", "ascension.antiphon.1.4": "взыде бг",
		"ascension.response.2": "спси нас сне бжий, вознесыйся", "ascension.antiphon.3.4": "приклоню в притчу",
		"ascension.ode.6.second.3": "что червлены", "ascension.ode.9.first.5": "радуйся бцде",
		"ascension.ode.9.second.4": "свет от света", "ascension.ode.9.katavasia": "радуйся",
		"w6.fri.prok.1": "бг наш на нбси", "w6.sat.second": "аду пленившуся",
		"fathers.kontakion": "апсл проповедание", "fathers.ode.9.fathers.4": "мертвым воскресение",
		"w7.mon.lic.1": "из чрева родился", "w7.thu.aposticha.end": "на гору елеонскую",
		"verse.1": "да воскреснет", "verse.2": "яко исчезает дым",
		"verse.3": "тако да погибнут", "verse.4": "сей день",
		"w2.mon.session.1": "гроб твой", "w2.thu.praise.1": "бголепное твое",
		"w3.mon.lic.end": "мироносицы жены", "w4.thu.lic.1": "предразоривый",
		"w5.sat.second": "да радуется небо", "w6.tue.second": "прозревый видится",
		"midfeast.reading.3": "премудрость созда", "midfeast.ode.9.katavasia": "чужде матерем",
		"midfeast.kinonik": "ядый мою плоть", "leave.forefeast.ode.9.troparion.5": "светоносная",
		"myrrh.kontakion": "радоватися мироносицам", "myrrh.joseph": "блгообразный иосиф",
		"paralytic.prok": "буди гдси", "paralytic.kontakion": "душу мою",
		"samaritan.kontakion": "верою", "midfeast.troparion": "преполовившуся празднику",
		"blind.ode.9.katavasia": "тя паче ума", "blind.kontakion": "душевныма очима",
		"thomas.ode.1.irmos": "поим вси людие", "thomas.ode.9.troparion.3": "тя яко бга",
		"thomas.kontakion": "любопытною десницею", "thomas.matins.prok": "похвали иерусалиме",
		"thomas.prok": "велий гдсь наш", "thomas.alleluia.2": "яко бг велий",
		"thomas.compline.ode.1.troparion.1": "воспоим бгу", "thomas.compline.ode.9.theotokion": "дивится вся тварь",
		"hypakoe": "предварившыя утро", "ode.1.irmos": "воскресения день", "ode.9.irmos": "светися", "homily": "аще кто блгочестив", "eve.0.prok.1": "кто бг велий", "eve.1.prok.4": "что ти есть море", "eve.5.prok.1": "дал еси", "spring.light": "источник еси", "lit.5.alleluia.3": "слыши дщи", "lit.5.alleluia.2": "бг прославляемь", "antiphon.2.3": "да познаем", "eve.gospel": "сущу позде", "thomas.17": "запечатану гробу",
	} {
		if !strings.HasPrefix(texts[k], start) {
			t.Errorf("%s = %.60s", k, texts[k])
		}
	}
	if g := texts["eve.gospel"]; !strings.HasSuffix(strings.TrimRight(g, ". :;"), "не иму веры") {
		t.Errorf("wrong end of John 20:19–25: %s", g)
	}
}

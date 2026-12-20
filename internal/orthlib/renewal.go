package orthlib

import (
	"strings"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// September 13 has no separate heading for great vespers. The Sunday
// rubric draws on several sections and prints the litiya doxastikon itself.
func renewalSunday(d *Doc) []corpus.Unit {
	var out []corpus.Unit
	add := func(key, kind, body string, tone int) {
		out = append(out, corpus.Unit{ID: "me.09.13.renewal." + key, Book: "menaion", Kind: kind, Lang: "cu", SourceID: "orthlib.mineya", Body: body, Tone: tone})
	}
	for i, p := range d.Paras {
		text := CleanText(pageRef.ReplaceAllString(p.Text(), ""))
		switch {
		case strings.Contains(text, "На лїті́и стїхи́ра хра́ма:"):
			add("temple", "rubric", "На лїті́и стїхи́ра хра́ма:", 0)
		case strings.HasPrefix(text, "Ѡ҆бновлє́нїѧ почита́ти, ве́тхїй"):
			add("lic.1", "sticheron", text, 6)
		case strings.HasPrefix(text, "Ѡ҆бновлѧ́йтесѧ бра́тїе, и҆"):
			add("lic.2", "sticheron", text, 6)
		case strings.HasPrefix(text, "Положи́лъ є҆сѝ сто́лпъ"):
			add("lic.3", "sticheron", text, 6)
		case strings.HasPrefix(text, "Па́мѧть ѡ҆бновле́нїй соверша́юще,"):
			add("lic.glory", "sticheron", text, 6)
		case strings.HasPrefix(text, "Дне́сь дре́во ꙗ҆ви́сѧ,"):
			add("litiya.now", "sticheron", text, 6)
		case strings.HasPrefix(text, "Бжⷭ҇твенное сокро́вище въ"):
			add("aposticha.now", "sticheron", text, 2)
		case strings.HasPrefix(text, "Животворѧ́щїй крⷭ҇тъ твоеѧ̀"):
			add("troparion", "troparion", text, 4)
		case strings.HasPrefix(text, "Просте́ръ мѡѷсе́й рꙋ́ки"):
			add("sedalen", "sedalen", text, 4)
		case strings.HasPrefix(text, "И҆́же въ нѣ́дрѣхъ"):
			add("litiya.glory", "sticheron", text, 5)
		case strings.HasPrefix(text, "[Глава̀ и҃] Ста̀"):
			add("paremia.1", "paremia", text, 0)
			if i > 0 {
				add("paremia.1.title", "title", CleanText(d.Paras[i-1].Text()), 0)
			}
		case strings.HasPrefix(text, "[Глава̀ г҃] Бг҃ъ"):
			add("paremia.2", "paremia", text, 0)
			if i > 0 {
				add("paremia.2.title", "title", CleanText(d.Paras[i-1].Text()), 0)
			}
		case strings.HasPrefix(text, "[Глава̀ ѳ҃] Премꙋ́дрость"):
			add("paremia.3", "paremia", text, 0)
			if i > 0 {
				add("paremia.3.title", "title", CleanText(d.Paras[i-1].Text()), 0)
			}
		}
		if _, tail, ok := strings.Cut(text, "До́мꙋ твоемꙋ̀ подоба́етъ"); ok {
			a, b, ok := strings.Cut(tail, " Дрꙋгі́й: ")
			if ok {
				add("verse.1", "verse", "До́мꙋ твоемꙋ̀ подоба́етъ"+a, 0)
				v, _, _ := strings.Cut(b, " Сла́ва,")
				add("verse.2", "verse", v, 0)
			}
		}
	}
	return out
}

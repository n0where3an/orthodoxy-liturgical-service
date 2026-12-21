package liturgy

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func studyHTML(t *testing.T, service, mode, lang2 string) string {
	t.Helper()
	d := civil(2026, time.November, 12)
	pl := &Planner{Rules: mustRules(t), Feasts: mustFeasts(t), Menaion: fakeCorpus{}}
	switch service {
	case "vespers":
		pl.Menaion = weekdayCorpus(d)
	case "matins", "typika":
		pl.Menaion = matinsCorpus(d, 1)
	case "compline":
		pl.Menaion = complineCorpus(d)
	}
	g := Generator{DataDir: dataDir(), Planner: pl, Texts: fakeCorpus{}}
	var b bytes.Buffer
	_, err := g.Generate(t.Context(), Request{Date: d, Service: service, Lang: "cu", Lang2: lang2, Mode: mode, Params: Params{Priest: true, Deacon: true}}, &b)
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestSeminarian(t *testing.T) {
	for _, service := range []string{"vespers", "matins", "first_hour", "third_hour", "sixth_hour", "ninth_hour", "compline", "midnight_office", "typika", "liturgy"} {
		t.Run(service, func(t *testing.T) {
			html := studyHTML(t, service, "seminarian", "")
			if !strings.Contains(html, "Гаслова") || !strings.Contains(html, `<aside class="actions"`) {
				t.Error("missing study notes")
			}
			if service == "liturgy" && (!strings.Contains(html, "BODY sl.lit.entrance_prayer") || !strings.Contains(html, ">Тайно</span>") || !strings.Contains(html, "Малый вход.")) {
				t.Error("missing secret prayer or entrance note")
			}
		})
	}
	for _, mode := range []string{"laity", "kliros"} {
		html := studyHTML(t, "vespers", mode, "")
		if strings.Contains(html, "Гаслова") || strings.Contains(html, "BODY sl.vespers.lamp_prayer.1") {
			t.Errorf("study content leaked into %s", mode)
		}
	}
}

func TestSeminarianParallel(t *testing.T) {
	html := studyHTML(t, "vespers", "seminarian", "en")
	if strings.Count(html, "одновременно с «INC ") < 2 {
		t.Error("missing simultaneous chant cues")
	}
	if strings.Count(html, "Предначинательный псалом.") != 1 || strings.Count(html, "BODY sl.vespers.lamp_prayer.1") != 2 {
		t.Error("parallel views should share notes but retain both prayers")
	}
}

func TestSeminarianReferences(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(dataDir(), "seminarian.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var guide map[string]map[string]string
	if err := yaml.Unmarshal(b, &guide); err != nil {
		t.Fatal(err)
	}
	for _, k := range studyLabels {
		if guide["_labels"][k] == "" {
			t.Errorf("_labels.%s missing", k)
		}
	}
	delete(guide, "_labels")
	for service, notes := range guide {
		tmpl, err := LoadTemplate(dataDir(), service)
		if err != nil {
			t.Fatal(err)
		}
		if notes["intro"] == "" {
			t.Errorf("%s missing introduction", service)
		}
		delete(notes, "intro")
		var visit func([]Node)
		visit = func(nodes []Node) {
			for _, n := range nodes {
				delete(notes, n.ID)
				visit(n.Children)
			}
		}
		visit(tmpl.Nodes)
		for id := range notes {
			t.Errorf("unknown node %s/%s", service, id)
		}
	}
}

func TestSeminarianActions(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(dataDir(), "seminarian-actions.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var actions map[string]map[string]ritualAction
	if err := yaml.Unmarshal(b, &actions); err != nil {
		t.Fatal(err)
	}
	for name, blocks := range actions {
		tmpl, err := LoadTemplate(dataDir(), name)
		if err != nil {
			t.Fatal(err)
		}
		var visit func([]Node)
		visit = func(nodes []Node) {
			for _, n := range nodes {
				if len(n.Children) > 0 {
					visit(n.Children)
					continue
				}
				if a, ok := blocks[n.ID]; ok {
					if a.Title == "" || a.Pages == "" || len(a.Steps) == 0 {
						t.Errorf("incomplete action %s/%s", name, n.ID)
					}
					for _, step := range a.Steps {
						if step.Who == "" || step.Text == "" || (!step.applies(Params{Priest: true}) && !step.applies(Params{Priest: true, Deacon: true})) {
							t.Errorf("invalid action %s/%s: %+v", name, n.ID, step)
						}
					}
					delete(blocks, n.ID)
				}
			}
		}
		visit(tmpl.Nodes)
		for id := range blocks {
			t.Errorf("unknown action node %s/%s", name, id)
		}
	}
}

func TestSeminarianRoles(t *testing.T) {
	solo := generateService(t, "liturgy", Params{Priest: true}, "seminarian")
	if strings.Contains(solo, "<strong>Диакон</strong>") || !strings.Contains(solo, "Сам несёт Евангелие") {
		t.Error("wrong entrance for a priest without a deacon")
	}
	reader := generateService(t, "first_hour", Params{}, "seminarian")
	if strings.Contains(reader, `class="actions"`) {
		t.Error("priest action in reader service")
	}
	parallel := studyHTML(t, "liturgy", "seminarian", "en")
	if strings.Count(parallel, "одновременно с «INC lit.peace…»") != 2 || strings.Count(parallel, "одновременно с «INC lit.small.again…»") != 4 {
		t.Error("antiphon prayers should accompany the litanies with a deacon")
	}
	if strings.Count(parallel, "Малый вход с Евангелием") != 1 || !strings.Contains(parallel, "вполоборота к нему") || strings.Contains(parallel, "Сам несёт Евангелие") {
		t.Error("wrong or duplicated entrance instructions")
	}
}

func TestSeminarianEntranceAndCensing(t *testing.T) {
	html := studyHTML(t, "liturgy", "seminarian", "")
	for _, part := range []string{
		"BODY sl.lit.blessed_is_the_entrance",
		"подносит ему Евангелие для целования",
		"прикладывается к нему",
		"Целует руку священника",
		"BODY lit.wisdom_aright",
		"Чтение Апостола",
		"Благословение чтеца",
		"BODY lit.wisdom",
		"Каждение при пении «Аллилуиа»",
		"кадит престол со всех сторон",
		"BODY sl.lit.gospel_prayer",
		"Окончив каждение, откладывает кадило",
		"BODY lit.deacon.bless_evangelist",
	} {
		_, after, found := strings.Cut(html, part)
		if !found {
			t.Fatalf("missing or out of order: %s", part)
		}
		html = after
	}
}

func TestSeminarianAnaphora(t *testing.T) {
	html := studyHTML(t, "liturgy", "seminarian", "")
	for _, part := range []string{
		"BODY lit.deacon.let_us_stand_aright",
		"Во время пения «Милость мира»",
		"через южную дверь входит в алтарь",
		"BODY ch.lit.mercy_of_peace",
		"благословляет народ",
		"BODY sl.lit.grace",
		"Воздевает руки",
		"BODY sl.lit.lift_up_your_hearts",
		"Обходит престол с южной стороны к северной",
		"Снятие звездицы с дискоса",
		"BODY sl.lit.triumphal_hymn",
		"указывает на Святой Хлеб",
		"указывает на Чашу",
		"Правой рукой берёт дискос",
		"BODY sl.lit.thine_own",
		"тропарь третьего часа",
		"Благословение Святого Хлеба",
		"Благословение Чаши",
		"Общее благословение Даров",
		"Каждение на «Изрядно",
		"Завершение евхаристического канона",
		"Вторая просительная ектения",
	} {
		_, after, ok := strings.Cut(html, part)
		if !ok {
			t.Fatalf("missing or misplaced anaphora instruction: %s", part)
		}
		html = after
	}
	solo := generateService(t, "liturgy", Params{Priest: true}, "seminarian")
	if !strings.Contains(solo, "Сам снимает звездицу") || strings.Contains(solo, "Возвращается на своё место и вновь веет рипидой") {
		t.Error("wrong actions for solo priest")
	}
}

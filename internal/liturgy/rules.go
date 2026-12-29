package liturgy

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"cel.dev/cel-go/cel"
	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/calendar"
	"github.com/n0where3an/orthodoxy-liturgical-service/internal/markchapters"
)

// Rule fills slots of a service when its condition holds. Rules are data.
//
// A service rule (no Slot) is chosen once per service: the highest-priority
// one whose condition holds. A slot rule (Slot set) fills one slot that the
// service rule left open, independently of which service rule was chosen —
// for texts that depend on the season rather than on the day's rank (e.g.
// the kontakion after the first hour, «Христос воскресе» before the hours).
type Rule struct {
	ID           string                  `yaml:"id"`
	Slot         string                  `yaml:"slot"`     // slot rule: the slot it fills
	With         SlotSelector            `yaml:"fill"`     // slot rule: how to fill it
	Service      string                  `yaml:"service"`  // one service, or
	Services     []string                `yaml:"services"` // several (e.g. all the hours)
	Priority     int                     `yaml:"priority"`
	When         string                  `yaml:"when"`
	Unsupported  string                  `yaml:"unsupported"` // the case is recognised but not implemented yet
	Template     string                  `yaml:"template"`    // template other than the service's own
	Slots        map[string]SlotSelector `yaml:"slots"`
	Book         string                  `yaml:"book"`          // the book of the declarative slots (seq.go): triodion, royal, eve
	TempleLitiya bool                    `yaml:"temple_litiya"` // Sunday vigil without a proper litiya

	prg cel.Program
}

// SlotSelector says where the texts of a slot come from.
type SlotSelector struct {
	// menaion | unit | feast | feast_and_menaion | none |
	// vespers_lic | vespers_glory_now | vespers_aposticha | vespers_troparia |
	// lection (Part: apostle | gospel; Kind: announce for the announcement)
	From    string `yaml:"from"`
	Section string `yaml:"section"` // vespers_glory_now: lic | aposticha
	Kind    string `yaml:"kind"`    // troparion, kontakion, ...
	// AlternateByHour: troparia and kontakia at the hours are said
	// alternately (Typikon). With n texts available, hour k (1st, 3rd, 6th,
	// 9th = 1..4) takes text ((k-1) mod n) + 1.
	AlternateByHour bool     `yaml:"alternate_by_hour"`
	Refs            []string `yaml:"refs"` // for from: unit
	Part            string   `yaml:"part"` // for from: feast(_and_menaion) — troparion | kontakion
	Repeat          int      `yaml:"repeat"`
	// from: rule — the declarative slot Slot (default: this slot's name) of
	// the rule Rule, filled for this rule's service (Facts.ruleSlotIn): one
	// description for the services that share it across files (YAML anchors
	// stay in one file).
	Rule string `yaml:"rule"`
	Slot string `yaml:"slot"`
	// Declarative slots (seq.go); Book: the day's book they read, else the
	// rule's.
	Book string `yaml:"book"`
	// Declarative slots (seq.go): the items in order, or alternatives;
	// Let names CEL values the items use.
	Seq   []SeqItem         `yaml:"seq"`
	Cases []SeqCase         `yaml:"cases"`
	Let   map[string]string `yaml:"let"`

	let map[string]cel.Program
}

// Rules is a loaded, compiled rule set.
type Rules struct {
	list      []*Rule // service rules, by priority
	slotRules []*Rule // slot rules, by priority
}

// dayEnv declares the variables rules may use.
func dayEnv() (*cel.Env, error) {
	return cel.NewEnv(
		cel.Variable("lent_saint", cel.BoolType),      // the polyeleos of 24 February or 9 March (lentSaintDay)
		cel.Variable("next_lent_saint", cel.BoolType), // the same for the next day
		cel.Variable("weekday", cel.IntType),          // 0 = Sunday
		cel.Variable("period", cel.StringType),
		cel.Variable("pascha_offset", cel.IntType),
		cel.Variable("departed", cel.StringType),       // the parental Saturday: meatfare, trinity, demetrius; ""
		cel.Variable("feast_period", cel.BoolType),     // in a forefeast, afterfeast or apodosis of a twelve feast
		cel.Variable("triodion_day", cel.StringType),   // publican, prodigal, sat_meatfare, meatfare, sat_cheesefare, cheesefare; ""
		cel.Variable("prep_kind", cel.StringType),      // what is sung with the Triodion on a preparatory Sunday and the Cheesefare Saturday (prepKind), ""
		cel.Variable("special_sunday", cel.StringType), // a Sunday or Saturday with readings of its own (specialSunday, specialSaturday), ""
		cel.Variable("council", cel.StringType),        // the Sunday of the fathers of the six councils / the seventh (councilSundayOf): six, seventh; ""
		cel.Variable("royal_hours", cel.StringType),    // the Royal Hours of nativity / theophany / great_fri are sung (royalHours), ""
		cel.Variable("eve", cel.StringType),            // the eve of nativity / theophany (24 December, 5 January), ""
		cel.Variable("bright_week", cel.BoolType),
		cel.Variable("tone", cel.IntType),
		cel.Variable("month", cel.IntType),
		cel.Variable("day", cel.IntType),
		cel.Variable("menaion_troparia", cel.IntType),
		cel.Variable("menaion_kontakia", cel.IntType),
		cel.Variable("feast", cel.StringType),  // twelve-feast id from the feast to its apodosis, or ""
		cel.Variable("apodosis", cel.BoolType), // the apodosis (отдание) of the feast
		cel.Variable("feast_day", cel.BoolType),
		// civil evening on which the vespers of the day are served (day − 1)
		cel.Variable("eve_month", cel.IntType),
		cel.Variable("eve_day", cel.IntType),
		cel.Variable("menaion_great_vespers", cel.BoolType),
		cel.Variable("typikon", cel.BoolType),                // -typikon: the Typikon instead of parish practice
		cel.Variable("eve_festal", cel.BoolType),             // the day before had a polyeleos/vigil or a twelve feast (vespers)
		cel.Variable("menaion_great_doxology", cel.BoolType), // the great doxology sung (the red sign)
		cel.Variable("typikon_sign", cel.StringType),         // none, six_fold, doxology, polyeleos, saint_vigil, vigil; "" without the Typikon
		cel.Variable("temple", cel.StringType),               // the -temple id, or ""
		cel.Variable("temple_kind", cel.StringType),          // lord, theotokos, saint, or ""
		cel.Variable("temple_feast", cel.BoolType),           // the patronal feast is today
		cel.Variable("lections_omitted", cel.BoolType),       // no ordinary Apostle and Gospel
		// The day's main Menaion service has great vespers with readings
		// (polyeleos, vigil, feast) / a litiya (vigil).
		cel.Variable("menaion_paremias", cel.BoolType),
		cel.Variable("menaion_litiya", cel.BoolType),
		// A polyeleos (vigil) service printed after the day's (the service "<DD>a").
		cel.Variable("menaion_appended", cel.BoolType),
		cel.Variable("appended_vigil", cel.BoolType),        // the day's vigil is that service, out of an afterfeast
		cel.Variable("procession_of_cross", cel.BoolType),   // 1 August, not the vigil of a church of the All-merciful Saviour
		cel.Variable("kinsmen_sunday", cel.BoolType),        // the Sunday after the Nativity (kinsmenSunday)
		cel.Variable("alleluia_saturday", cel.BoolType),     // a Saturday with «Аллилуиа» for the departed (alleluiaSaturday)
		cel.Variable("kinsmen_monday", cel.BoolType),        // the kinsmen's service on Monday 26 December (kinsmenTransferred)
		cel.Variable("menaion_own_troparion", cel.BoolType), // a troparion of the day's own, not of the General Menaion
		cel.Variable("forefeast_day", cel.BoolType),         // a weekday or Saturday of a forefeast (forefeastDays)
		cel.Variable("menaion_exapostilaria", cel.BoolType), // the day's Menaion has its own exapostilaria (its own matins)
		cel.Variable("menaion_praises", cel.BoolType),       // the day's Menaion has stichera at the praises (the great doxology)
		// The Octoechos and the Menaion: the ordinary period and the weekdays before the Cheesefare Saturday (octoechosDay).
		cel.Variable("octoechos_day", cel.BoolType),
		// A weekday apodosis with nothing but the feast's service (apodosis_vespers.go).
		cel.Variable("feast_alone", cel.BoolType),
		// Monday to Friday after the Sunday of the Prodigal Son.
		cel.Variable("meatfare_week", cel.BoolType),
		cel.Variable("cheesefare", cel.StringType), // Monday to Friday of the cheesefare week: mon … fri; ""
		cel.Variable("three_bows", cel.BoolType),   // its Wednesday or Friday with the Meeting, its forefeast or afterfeast
		// The weekday of Great Lent whose Triodion vespers are sung (Facts.LentVespersDay), "".
		cel.Variable("lent_vespers", cel.StringType),
		// The next day is a twelve feast, of a polyeleos or higher, or has great vespers (the Presanctified).
		cel.Variable("next_festal", cel.BoolType),
	)
}

// LoadRules reads every YAML file in data/rules.
func LoadRules(dataDir string) (*Rules, error) {
	env, err := dayEnv()
	if err != nil {
		return nil, err
	}
	senv, err := seqEnv(env)
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(dataDir, "rules", "*.yaml"))
	if err != nil {
		return nil, err
	}
	rs := &Rules{}
	ids := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var list []*Rule
		if err := yaml.Unmarshal(b, &list); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		for _, r := range list {
			if ids[r.ID] {
				return nil, fmt.Errorf("%s: duplicate rule id %q", f, r.ID)
			}
			ids[r.ID] = true
			when := r.When
			if strings.TrimSpace(when) == "" {
				when = "true"
			}
			ast, iss := env.Compile(when)
			if iss != nil && iss.Err() != nil {
				return nil, fmt.Errorf("%s: rule %s: %w", f, r.ID, iss.Err())
			}
			if ast.OutputType() != cel.BoolType {
				return nil, fmt.Errorf("%s: rule %s: condition is not boolean", f, r.ID)
			}
			if r.prg, err = env.Program(ast); err != nil {
				return nil, err
			}
			if !books[r.Book] {
				return nil, fmt.Errorf("%s: rule %s: book %q (triodion, royal, eve)", f, r.ID, r.Book)
			}
			for name, sel := range r.Slots {
				if sel.Book == "" {
					sel.Book = r.Book
				}
				if !books[sel.Book] {
					return nil, fmt.Errorf("%s: rule %s, slot %s: book %q (triodion, royal, eve)", f, r.ID, name, sel.Book)
				}
				r.Slots[name] = sel
				switch {
				case sel.declarative():
					if err := sel.compileSeq(senv); err != nil {
						return nil, fmt.Errorf("%s: rule %s, slot %s: %w", f, r.ID, name, err)
					}
				case sel.From == "rule":
					if err := sel.compileLet(senv); err != nil {
						return nil, fmt.Errorf("%s: rule %s, slot %s: %w", f, r.ID, name, err)
					}
				case len(sel.Let) > 0:
					return nil, fmt.Errorf("%s: rule %s, slot %s: let without seq, cases or from: rule", f, r.ID, name)
				}
				r.Slots[name] = sel
			}
			if r.With.declarative() {
				if err := r.With.compileSeq(senv); err != nil {
					return nil, fmt.Errorf("%s: rule %s: %w", f, r.ID, err)
				}
			}
			if r.Slot != "" {
				rs.slotRules = append(rs.slotRules, r)
			} else {
				rs.list = append(rs.list, r)
			}
		}
	}
	byPriority := func(l []*Rule) func(i, j int) bool {
		return func(i, j int) bool { return l[i].Priority > l[j].Priority }
	}
	sort.SliceStable(rs.list, byPriority(rs.list))
	sort.SliceStable(rs.slotRules, byPriority(rs.slotRules))
	if err := rs.checkRuleRefs(); err != nil {
		return nil, err
	}
	return rs, nil
}

// Facts are the day context plus corpus availability, as seen by rules.
type Facts struct {
	Day     calendar.DayContext
	Menaion map[string][]string // kind -> unit ids of the day, in order
	Feast   *Feast              // twelve feast whose period (feast..apodosis) contains the day
	// LentSaint: the day keeps the polyeleos of 24 February or 9 March,
	// possibly transferred (lentSaintDay); NextLentSaint: the next day does.
	LentSaint, NextLentSaint bool
	// Octoechos daily-vespers units of the day's tone and weekday.
	Octoechos map[string][]string
	// SundayOctoechos: the Sunday matins of the tone, for the canon of the
	// Theotokos of a saint with a sign (Типикон, гл. 11; theotokosCanon).
	SundayOctoechos map[string][]string
	// Special: a Sunday with readings of its own (specialSunday), and its
	// units ms.<id>.<suffix> by suffix («troparion», «lit.apostle»).
	Special      string
	SpecialUnits map[string]string
	// TriodionDay: a Sunday or Saturday of the Lenten Triodion with a service
	// of its own, or a weekday of Great Lent, w<week>_<day> (triodionDay);
	// Triodion: its units tp.<id>.<suffix> by suffix.
	TriodionDay string
	Triodion    map[string]string
	// MainPrefix: set in a view whose Menaion map is another book's units
	// (triodionView): mainMenaion takes them as they are.
	MainPrefix string
	// NewMartyrs: the Sunday of the New Martyrs of Russia; Menaion is their
	// service (new_martyrs.go).
	NewMartyrs bool
	// Council: the Sunday of the fathers of the councils, "six" or
	// "seventh"; Menaion is their service (council.go).
	Council string
	// TempleCanon: the canon of the church's patron at Saturday matins
	// («ode.<O>.troparion»…, temple_canon.go).
	TempleCanon map[string][]string
	// ForceTheotokosCanon: the canon of the Theotokos on 6 and the day's on 8
	// (a Saturday of Great Lent: «канон храма… на з, и стаго… на и»);
	// KatavasiaFixed: the katavasia is Katavasia's, not the last irmos.
	ForceTheotokosCanon, KatavasiaFixed bool
	// RoyalHours: the feast whose Royal Hours are sung on the day
	// (royalHours); Royal: their units rh.<feast>.<suffix> by suffix.
	RoyalHours string
	Royal      map[string]string
	// EveOf: the feast whose eve the day is (eveOf); Eve: its vespers with
	// the liturgy, ev.<feast>.<suffix> by suffix; EveFeast: the feast.
	EveOf    string
	Eve      map[string]string
	EveFeast *Feast
	// Tones of Menaion troparia (for the dismissal theotokion).
	Tones map[string]int
	// Temple: the dedication of the church, nil when not given.
	Temple *Temple
	// Of: whose a Menaion troparion or kontakion is, from its heading
	// («праздника», «апсла», …); only when the corpus provides it.
	Of map[string]string
	// CopiedFrom: the unit a troparion or kontakion of the Menaion is copied
	// from (Meta «copied_from»: om.* — the General Menaion).
	CopiedFrom map[string]string
	// EveFestal: the day before has a polyeleos or vigil, or is a twelve
	// feast (vespers: the third kathisma of its matins is read at them).
	EveFestal bool
	// Typikon: follow the Typikon where parish practice differs (-typikon).
	Typikon bool
	// Psalmody: "short", "sung" or "read" (Params.Psalmody).
	Psalmody string
	// Sign: the highest sign of the day in the Typikon's calendar (ch. 48):
	// none, six_fold, doxology, polyeleos, saint_vigil, vigil; "" when the
	// Typikon is not in the corpus.
	Sign string
	// rules: the rule set, for the Go code that uses the declarative slot of
	// another rule (ruleSlot).
	rules *Rules
	// OdeVerses: the verses of the biblical odes by ode (matins with -typikon).
	OdeVerses map[int][]string
	// OdeSet: the set of the biblical odes the day takes: "weekday" (six-fold
	// rank and lower), "feast" (doxology and higher, feasts, fore- and
	// afterfeasts) or "sunday".
	OdeSet string
	// Refrains: the refrains of the 9th ode of the day's feast
	// (ir.pripev.<feast>.*), when it has them.
	Refrains map[string]bool
	// RefrainSet: the day's own refrains instead of its feast's (dayRefrains);
	// RefrainThird: those of its third canon.
	RefrainSet, RefrainThird string
	// Katavasia: the irmos sung as katavasia after each ode (Sunday matins).
	Katavasia map[int]string
	// KatavasiaDefault: «Отверзу уста моя» (Sunday matins).
	KatavasiaDefault map[int]string
	// KatavasiaSeasonal: Katavasia is of a season (data/calendar/katavasia.yaml periods).
	KatavasiaSeasonal bool
	// Eothinon: the number of the Sunday matins Gospel (1..11), 0 if none.
	Eothinon int
	// FeastMenaion: the Menaion units of the day of the feast (f.Feast), in
	// its afterfeast (the zadostoinik of the feast).
	FeastMenaion map[string][]string
	// LentVespersDay: the weekday of Great Lent (w<N>_<day>) whose Triodion
	// vespers («в X вечера») are sung: at the daily vespers the eve's (the
	// vespers of Tuesday: w<N>_mon), at the Presanctified the day's own;
	// LentVespers: its units tp.<day>.vespers.<suffix> by suffix.
	LentVespersDay string
	LentVespers    map[string]string
	// Headings: the headings of some Menaion units by id (lentHeadings).
	Headings map[string]string
	// NextMenaion, NextOctoechos: the Menaion and the Octoechos vespers of the
	// next day (the vespers of the Presanctified belong to it); NextFestal:
	// the next day is a great feast (twelve, polyeleos, great vespers).
	NextMenaion, NextOctoechos map[string][]string
	// Cheesefare: Monday to Friday of the cheesefare week: mon … fri; its
	// Triodion is Triodion, TriodionDay stays "" (cheesefare.go).
	Cheesefare string
	// MovedTriode: the triodes of the day of the Meeting, SaturdaySaint: the
	// canon of the saint of the Cheesefare Saturday, both read at compline.
	MovedTriode, SaturdaySaint []SlotItem
	// Joined: the Menaion of 31 January sung with the forefeast of the Meeting
	// moved from the Meatfare Saturday (joinedForefeast).
	Joined     map[string][]string
	NextFestal bool
}

// ofFeast: a hymn of the (fore-, after-) feast, not of the saint.
func (f Facts) ofFeast(id string) bool {
	of := f.Of[id]
	return strings.HasPrefix(of, "праздн") || strings.HasPrefix(of, "предпразднств") || strings.HasPrefix(of, "попразднств")
}

// fromGeneralMenaion: a hymn taken from the General Menaion, the day's having none.
func (f Facts) fromGeneralMenaion(id string) bool { return strings.HasPrefix(f.CopiedFrom[id], "om.") }

// ownTroparion: the day's main service has a troparion of its own, not one of
// the General Menaion.
func (f Facts) ownTroparion() bool {
	for _, id := range mainMenaion(f, "troparion") {
		if !f.fromGeneralMenaion(id) {
			return true
		}
	}
	return false
}

func (f Facts) vars() map[string]any {
	eve := f.Day.Date.Eve()
	feast, feastDay, apodosis := "", false, false
	if f.Feast != nil {
		feast, feastDay, apodosis = f.Feast.ID, f.Feast.IsFeastDay(f.Day), f.Feast.IsApodosis(f.Day)
	}
	temple, templeKind := "", ""
	if f.Temple != nil {
		temple, templeKind = f.Temple.ID, string(f.Temple.Kind)
	}
	v := map[string]any{
		"typikon":                f.Typikon,
		"eve_festal":             f.EveFestal,
		"menaion_great_doxology": f.greatDoxology(),
		"typikon_sign":           f.Sign,
		"temple":                 temple,
		"temple_kind":            templeKind,
		"temple_feast":           f.Temple.IsFeastDay(int(f.Day.Menaion.Month), f.Day.Menaion.Day),
		"feast":                  feast,
		"apodosis":               apodosis,
		"feast_day":              feastDay,
		"eve_month":              int64(eve.Month()),
		"eve_day":                int64(eve.Day()),
		"menaion_great_vespers":  len(mainMenaion(f, "vespers.great")) > 0,
		"lections_omitted":       f.Day.Lections.Omitted,
		"menaion_paremias":       len(mainMenaion(f, "gvespers.paremia")) >= 3,
		"menaion_litiya":         len(mainMenaion(f, "gvespers.litiya.sticheron")) > 0,
		"menaion_appended":       hasAppendedService(f),
		"appended_vigil":         f.appendedVigil(),
		"kinsmen_sunday":         kinsmenSunday(f),
		"kinsmen_monday":         kinsmenTransferred(f),
		"procession_of_cross":    menaionKey(f) == "08.01" && f.MainPrefix == "",
		"menaion_own_troparion":  f.ownTroparion(),
		"forefeast_day":          f.forefeastDay(),
		"menaion_exapostilaria":  len(mainMenaion(f, "matins.exapostilarion")) > 0,
		"menaion_praises":        len(mainMenaion(f, "matins.praises.sticheron")) > 0,
		"weekday":                int64(f.Day.Weekday),
		"period":                 f.Day.Period.String(),
		"octoechos_day":          octoechosDay(f.Day),
		"feast_alone":            feastAlone(f),
		"meatfare_week":          meatfareWeek(f.Day),
		"cheesefare":             cheesefareDay(f.Day),
		"three_bows":             f.threeBows(),
		"lent_saint":             f.LentSaint,
		"next_lent_saint":        f.NextLentSaint,
		"pascha_offset":          int64(f.Day.PaschaOffset),
		"departed":               f.Day.Departed,
		"feast_period":           f.inFeastPeriod(),
		"prep_kind":              f.prepKind(),
		"special_sunday":         f.Special,
		"triodion_day":           f.TriodionDay,
		"council":                f.Council,
		"royal_hours":            f.RoyalHours,
		"eve":                    f.EveOf,
		"bright_week":            f.Day.BrightWeek,
		"tone":                   int64(f.Day.Tone),
		"month":                  int64(f.Day.Menaion.Month),
		"day":                    int64(f.Day.Menaion.Day),
		"menaion_troparia":       int64(len(f.Menaion["troparion"])),
		"menaion_kontakia":       int64(len(f.Menaion["kontakion"])),
		"lent_vespers":           f.LentVespersDay,
		"next_festal":            f.NextFestal,
	}
	v["alleluia_saturday"] = alleluiaSaturday(v)
	return v
}

// alleluiaSaturday: a Saturday with «Аллилуиа» for the departed (Типикон, гл.
// 13): the Saturday of St Demetrius, and a saint of the Menaion without a
// troparion of their own (the General Menaion's) and without a sign; out of
// the feasts, forefeasts, afterfeasts and the Triodion.
func alleluiaSaturday(v map[string]any) bool {
	b := func(k string) bool { x, _ := v[k].(bool); return x }
	s := func(k string) string { x, _ := v[k].(string); return x }
	if v["weekday"] != int64(time.Saturday) || !b("octoechos_day") || s("feast") != "" || s("triodion_day") != "" {
		return false
	}
	if s("departed") == "demetrius" {
		return true
	}
	sign := s("typikon_sign")
	return s("departed") == "" && !b("feast_period") && !b("forefeast_day") && !b("menaion_own_troparion") &&
		v["menaion_troparia"].(int64) > 0 && (sign == "" || sign == "none") &&
		!b("menaion_great_vespers") && !b("menaion_great_doxology")
}

// Match returns the highest-priority rule of the service whose condition holds.
func (rs *Rules) Match(service string, f Facts) (*Rule, error) {
	vars := f.vars()
	for _, r := range rs.list {
		if !r.appliesTo(service) {
			continue
		}
		out, _, err := r.prg.Eval(vars)
		if err != nil {
			return nil, fmt.Errorf("rule %s: %w", r.ID, err)
		}
		if ok, _ := out.Value().(bool); ok {
			return r, nil
		}
	}
	return nil, fmt.Errorf("no rule for %s on %v", service, f.Day.Date)
}

func (r *Rule) appliesTo(service string) bool {
	if r.Service == service {
		return true
	}
	for _, s := range r.Services {
		if s == service {
			return true
		}
	}
	return false
}

// HourPosition is the place of an hour in the order of the hours (1st, 3rd,
// 6th, 9th = 1..4); 0 for other services.
func HourPosition(service string) int {
	return map[string]int{"first_hour": 1, "third_hour": 2, "sixth_hour": 3, "ninth_hour": 4}[service]
}

// MenaionLister lists unit ids by prefix (implemented by corpus.Store).
type MenaionLister interface {
	ListIDs(ctx context.Context, prefix string) ([]string, error)
	UnitTones(ctx context.Context, ids []string) (map[string]int, error)
}

// metaLister reads a meta field of units (corpus.Store); optional.
type metaLister interface {
	UnitMeta(ctx context.Context, ids []string, key string) (map[string]string, error)
}

// MenaionFacts collects the Menaion troparia/kontakia of the day. Services of
// a day are files "DD" and "DDp" etc.; the main one comes first. The service
// of a Sunday near the day ("25pn", the New Martyrs of Russia; "16pn",
// "11pn", the fathers of the councils) is not the day's: sundayService; nor
// is a local one ("16m"): localService.
func MenaionFacts(ctx context.Context, l MenaionLister, md calendar.MonthDay) (map[string][]string, error) {
	return menaionFacts(ctx, l, fmt.Sprintf("me.%02d.%02d", int(md.Month), md.Day),
		func(service string) bool {
			return !strings.HasSuffix(service, "pn") && !strings.HasSuffix(service, "m")
		})
}

// menaionFacts: the units under prefix of the services (file stems) kept.
func menaionFacts(ctx context.Context, l MenaionLister, prefix string, keep func(service string) bool) (map[string][]string, error) {
	ids, err := l.ListIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	type item struct {
		service string
		kind    string
		n       int
		id      string
	}
	var items []item
	for _, id := range ids {
		// me.MM.DD[suffix].<kind…>[.N]
		parts := strings.Split(id, ".")
		if len(parts) < 4 || !keep(parts[2]) {
			continue
		}
		kind, n := splitKindN(parts[3:])
		items = append(items, item{parts[2], kind, n, id})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].service != items[j].service {
			return len(items[i].service) < len(items[j].service) ||
				(len(items[i].service) == len(items[j].service) && items[i].service < items[j].service)
		}
		return items[i].n < items[j].n
	})
	out := map[string][]string{}
	for _, it := range items {
		out[it.kind] = append(out[it.kind], it.id)
	}
	return out, nil
}

// singOptionalLitiya makes the litiya left to the superior's choice
// (litiya_optional.*) the litiya of the service; it is sung also on the
// church's own feast («аще же храм… или изволит настоятель», 20 July). A
// service has only one of the two; units of the day's other services may
// stand beside it.
func singOptionalLitiya(menaion map[string][]string) {
	for _, part := range []string{"sticheron", "glory", "now", "glory_now"} {
		if ids := menaion["gvespers.litiya_optional."+part]; len(ids) > 0 {
			k := "gvespers.litiya." + part
			menaion[k] = append(menaion[k], ids...)
		}
	}
}

// FillSlotRules fills the slots of service not set yet from slot rules.
func (rs *Rules) FillSlotRules(service string, f Facts, slots map[string][]SlotItem) error {
	vars := f.vars()
	for _, r := range rs.slotRules {
		if !r.appliesTo(service) {
			continue
		}
		if _, done := slots[r.Slot]; done {
			continue
		}
		out, _, err := r.prg.Eval(vars)
		if err != nil {
			return fmt.Errorf("rule %s: %w", r.ID, err)
		}
		if ok, _ := out.Value().(bool); !ok {
			continue
		}
		items, err := r.With.resolve(r.Slot, f, service)
		if err != nil {
			return fmt.Errorf("rule %s: %w", r.ID, err)
		}
		slots[r.Slot] = items
	}
	return nil
}

// splitKindN splits "vespers.lic.sticheron.3" into ("vespers.lic.sticheron", 3)
// and "vespers.lic.glory" into ("vespers.lic.glory", 1).
func splitKindN(parts []string) (string, int) {
	var n int
	if _, err := fmt.Sscanf(parts[len(parts)-1], "%d", &n); err == nil && len(parts) > 1 {
		return strings.Join(parts[:len(parts)-1], "."), n
	}
	return strings.Join(parts, "."), 1
}

// OctoechosFacts lists the Octoechos daily-vespers units for the tone and
// day: kind ("vespers.lic.sticheron") -> ids in order.
func OctoechosFacts(ctx context.Context, l MenaionLister, tone int, day time.Weekday) (map[string][]string, error) {
	prefix := fmt.Sprintf("oc.%d.%s.", tone, WeekdayKey(day))
	ids, err := l.ListIDs(ctx, prefix)
	if err != nil {
		return nil, err
	}
	type item struct {
		kind string
		n    int
		id   string
	}
	var items []item
	for _, id := range ids {
		kind, n := splitKindN(strings.Split(strings.TrimPrefix(id, prefix), "."))
		items = append(items, item{kind, n, id})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].kind != items[j].kind {
			return items[i].kind < items[j].kind
		}
		return items[i].n < items[j].n
	})
	out := map[string][]string{}
	for _, it := range items {
		out[it.kind] = append(out[it.kind], it.id)
	}
	return out, nil
}

// WeekdayKey names a weekday in unit keys.
func WeekdayKey(d time.Weekday) string {
	return [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}[d]
}

// ruleSlot fills the declarative slot of the rule with that id, for f and
// the rule's service; vars replace the slot's let of the same name (e.g. the
// odes of a canon). Go code that combines a service with another (the
// Annunciation) takes the other's texts so, from its one description in the
// rules.
func (f Facts) ruleSlot(rule, slot string, vars map[string]any) ([]SlotItem, error) {
	return f.ruleSlotIn(rule, slot, "", vars)
}

// ruleSlotIn is ruleSlot for service ("": the rule's own). The rules that
// take another rule's slot (from: rule, an item {rule, slot}) pass their
// own service: one slot serves all the hours.
func (f Facts) ruleSlotIn(rule, slot, service string, vars map[string]any) ([]SlotItem, error) {
	if f.rules == nil {
		return nil, fmt.Errorf("rule %s: no rules in the facts", rule)
	}
	for _, r := range f.rules.list {
		if r.ID != rule {
			continue
		}
		sel, ok := r.Slots[slot]
		if !ok || !sel.declarative() {
			return nil, fmt.Errorf("rule %s: no declarative slot %s", rule, slot)
		}
		if service == "" {
			service = r.Service
		}
		if service == "" && len(r.Services) > 0 {
			service = r.Services[0]
		}
		items, err := sel.resolveSeq(f, service, vars)
		if err != nil {
			return nil, fmt.Errorf("rule %s, slot %s: %w", rule, slot, err)
		}
		return items, nil
	}
	return nil, fmt.Errorf("no rule %s", rule)
}

// checkRuleRefs: every `from: rule` and every item {rule, slot} names a
// declarative slot of a rule.
func (rs *Rules) checkRuleRefs() error {
	byID := map[string]*Rule{}
	for _, r := range rs.list {
		byID[r.ID] = r
	}
	check := func(rule, slot string) error {
		t := byID[rule]
		if t == nil {
			return fmt.Errorf("no rule %q", rule)
		}
		if ts, ok := t.Slots[slot]; !ok || !ts.declarative() {
			return fmt.Errorf("rule %s has no declarative slot %s", rule, slot)
		}
		return nil
	}
	var items func([]SeqItem) error
	items = func(list []SeqItem) error {
		for _, it := range list {
			if it.Rule != "" {
				if err := check(it.Rule, it.Slot); err != nil {
					return err
				}
			}
			if err := items(it.Seq); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range rs.list {
		for name, sel := range r.Slots {
			err := items(sel.Seq)
			for _, c := range sel.Cases {
				if err == nil {
					err = items(c.Seq)
				}
			}
			if err == nil && sel.From == "rule" {
				err = check(sel.Rule, sel.slotName(name))
				for k := range sel.Let {
					if _, ok := byID[sel.Rule].Slots[sel.slotName(name)].Let[k]; err == nil && !ok {
						err = fmt.Errorf("rule %s, slot %s has no let %s", sel.Rule, sel.slotName(name), k)
					}
				}
			}
			if err != nil {
				return fmt.Errorf("rule %s, slot %s: %w", r.ID, name, err)
			}
		}
	}
	return nil
}

// slotName: the slot of another rule that `from: rule` takes.
func (sel SlotSelector) slotName(name string) string {
	if sel.Slot != "" {
		return sel.Slot
	}
	return name
}

// Fill resolves the rule's slot selectors into slot items for service.
func (r *Rule) Fill(f Facts, service string) (map[string][]SlotItem, error) {
	slots := map[string][]SlotItem{}
	for name, sel := range r.Slots {
		items, err := sel.resolve(name, f, service)
		if err != nil {
			return nil, err
		}
		if items == nil { // an empty slot is [] in the plan, whatever filled it
			items = []SlotItem{}
		}
		slots[name] = items
	}
	return slots, nil
}

func (sel SlotSelector) resolve(name string, f Facts, service string) ([]SlotItem, error) {
	if sel.declarative() {
		items, err := sel.resolveSeq(f, service, nil)
		if err != nil {
			return nil, fmt.Errorf("slot %s: %w", name, err)
		}
		return items, nil
	}
	items := []SlotItem{}
	{
		switch sel.From {
		case "rule":
			// The let are the other slot's, computed here.
			vars, err := sel.evalLet(slotScope(f, sel.Book, service), nil)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			rs, err := f.ruleSlotIn(sel.Rule, sel.slotName(name), service, vars)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, rs...)
		case "menaion":
			avail := f.Menaion[sel.Kind]
			if len(avail) == 0 {
				return nil, fmt.Errorf("slot %s: no Menaion %s for %02d.%02d in the corpus",
					name, sel.Kind, int(f.Day.Menaion.Month), f.Day.Menaion.Day)
			}
			k := 1
			if sel.AlternateByHour && HourPosition(service) > 0 {
				k = HourPosition(service)
			}
			items = append(items, SlotItem{Ref: avail[(k-1)%len(avail)], Repeat: sel.Repeat})
		case "ann_weekday":
			if name == "aposticha" {
				id, m := f.Triodion["matins.aposticha.idiomelon"], f.Triodion["matins.aposticha.martyricon"]
				if id == "" || m == "" {
					return nil, fmt.Errorf("%s: incomplete aposticha", f.TriodionDay)
				}
				return []SlotItem{choir(id), reader("ch.matins.aposticha.verse.2"), choir(id), reader("ch.matins.aposticha.verse.3"), choir(m), reader("common.glory_now"), choir(annVigil + "praises.glory")}, nil
			}
			if f.TriodionDay == "w5_thu" {
				return matinsSedalny(f, 1)
			}
			for _, section := range []string{"2", "3"} {
				a, err := lentenMatinsSlot(SlotSelector{From: "lm_sedalny", Section: section}, f)
				if err != nil {
					return nil, err
				}
				items = append(items, a...)
			}
			return items, nil
		case "ann_typika":
			if f.Feast == nil {
				return nil, fmt.Errorf("slot %s: no feast for the Annunciation typika", name)
			}
			var day string
			switch f.Day.PaschaOffset {
			case -6, -5, -4, -1:
				day = "tp." + f.TriodionDay + ".kontakion"
			case -2:
				day = "rh.great_fri.kontakion"
			}
			if day != "" {
				items = append(items, reader(day), reader("common.glory_now"))
			}
			return append(items, reader(f.Feast.Kontakion)), nil
		case "mark_chapters":
			md := f.Day.Menaion
			all := service == "mark_chapters_all"
			if !all && (md.Month != 3 || md.Day < 24 || md.Day > 26) {
				return nil, &InputError{fmt.Errorf("the Mark chapters of the Annunciation are chosen on 24–26 March (Julian); use mark_chapters_all for the whole set")}
			}
			chapters := markchapters.Annunciation
			if !all {
				chapters = markchapters.Select(md.Day, f.Day.PaschaOffset)
			}
			for _, ch := range chapters {
				for i := ch.First; i <= ch.Last; i++ {
					items = append(items, SlotItem{Ref: ch.ID(i), Performer: Reader, Heading: ch.Heading(i)})
				}
			}
		case "lent_saint":
			return lentSaintSlot(name, f)
		case "thomas_gospel":
			return thomasGospel(f)
		case "thomas_canon":
			return thomasCanon(f, sel.Section)
		case "ann_holy_week":
			as, err := annunciationHolyWeek(name, sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "ann_vigil":
			as, err := annunciationVigil(name, sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "annunciation":
			as, err := annunciationVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "prep_sunday", "prep_saturday", "prep_departed", "prep_kontakion":
			slot := map[string]func(SlotSelector, Facts) ([]SlotItem, error){"prep_sunday": prepSundaySlot,
				"prep_saturday": prepSaturdaySlot, "prep_departed": departedVespersSlot, "prep_kontakion": prepComplineKontakion}[sel.From]
			ps, err := slot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ps...)
		case "tv_lic", "tv_glory_now", "tv_aposticha", "tv_troparia":
			vs, err := triodionVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, vs...)
		case "ty_kontakia", "ty_beatitudes":
			ts, err := typikaSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ts...)
		case "ak_canon":
			as, err := akathistCanon(f, sel.Section)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "gs_canon":
			gs, err := greatSaturdayCanon(sel, f, service)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, gs...)
		case "pm_alleluia", "pm_troparia", "pm_sedalny", "pm_evlogitaria", "pm_departed_sedalen", "pm_canon",
			"pm_sedalen", "pm_kontakion", "pm_exapostilaria", "pm_praises", "pm_aposticha", "pm_end_troparia":
			ps, err := parentalMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ps...)
		case "lm_alleluia", "lm_troparia", "lm_sedalny", "lm_sedalen", "lm_leave_sedalen", "lm_leave_praises", "lm_canon", "lm_kontakion", "lm_exapostilaria",
			"lm_aposticha", "lm_end_troparia":
			ls, err := lentenMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ls...)
		case "cf_alleluia", "cf_troparia", "cf_sedalen", "cf_canon", "cf_kontakion", "cf_exapostilaria",
			"cf_matins_aposticha", "cf_lic", "cf_prokeimenon", "cf_vespers_aposticha", "cf_hours":
			cs, err := cheesefareSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, cs...)
		case "triodion_hours":
			hs, err := triodionHours(f, sel.Part, HourPosition(service))
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, hs...)
		case "annunciation_hours":
			hs, err := annunciationHours(f, sel.Part, HourPosition(service))
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, hs...)
		case "sunday_hours":
			hs, err := sundayHours(f, sel.Part, HourPosition(service))
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, hs...)
		case "lent_sunday_eve":
			ls, err := lentSundayEveSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ls...)
		case "lent_vespers":
			ls, err := lentenVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ls...)
		case "unit":
			for _, ref := range sel.Refs {
				ref = strings.NewReplacer("{day}", WeekdayKey(f.Day.Weekday), "{tone}", fmt.Sprint(f.Day.Tone)).Replace(ref)
				items = append(items, SlotItem{Ref: ref, Repeat: sel.Repeat})
			}
		case "ap_vespers":
			vs, err := apodosisVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, vs...)
		case "vespers_lic", "vespers_glory_now", "vespers_aposticha", "vespers_troparia":
			vs, err := vespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, vs...)
		case "feast", "feast_and_menaion":
			if f.Feast == nil {
				return nil, fmt.Errorf("slot %s: no twelve feast on %v", name, f.Day.Date)
			}
			ref, err := f.Feast.Part(sel.Part)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			if sel.From == "feast" {
				items = append(items, SlotItem{Ref: ref, Repeat: sel.Repeat})
				break
			}
			// Afterfeast: the feast's hymn alternates with the saint's.
			avail := []string{ref}
			for _, id := range f.Menaion[sel.Kind] {
				if id != ref {
					avail = append(avail, id)
				}
			}
			k := 1
			if sel.AlternateByHour && HourPosition(service) > 0 {
				k = HourPosition(service)
			}
			items = append(items, SlotItem{Ref: avail[(k-1)%len(avail)], Repeat: sel.Repeat})
		case "matins_troparia", "matins_sedalny", "matins_canon", "matins_sedalen", "matins_kontakion",
			"matins_exapostilaria", "matins_aposticha", "sat_sedalny", "sat_aposticha":
			ms, err := matinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ms...)
		case "midnight_canon", "midnight_hypakoe":
			ms, err := midnightSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ms...)
		case "compline_canon", "compline_troparia":
			cs, err := complineSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, cs...)
		case "ff_troparia", "ff_sedalny", "ff_canon", "ff_sedalen", "ff_kontakion", "ff_exapostilaria", "ff_praises",
			"ff_aposticha", "ff_end_troparia":
			fs, err := forefeastMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, fs...)
		case "av_troparia", "av_sedalny", "av_magnification", "av_prokeimenon", "av_gospel", "av_ps50", "av_canon",
			"av_sedalen", "av_kontakion", "av_exapostilaria", "av_praises", "av_end_troparia":
			as, err := appendedVigilSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "indiction":
			is, err := indictionSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, is...)
		case "pc_troparia", "pc_sedalny_1", "pc_canon", "pc_sedalen", "pc_kontakion", "pc_end_troparia":
			ps, err := processionOfCrossSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ps...)
		case "afp_troparia", "afp_sedalny", "afp_magnification", "afp_prokeimenon", "afp_gospel", "afp_ps50",
			"afp_canon", "afp_sedalen", "afp_kontakion", "afp_exapostilaria", "afp_praises", "afp_end_troparia":
			as, err := afterfeastPolyeleosSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "af_troparia", "af_sedalny", "af_canon", "af_sedalen", "af_kontakion", "af_exapostilaria":
			as, err := afterfeastMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "sm_troparia", "sm_sedalny", "sm_evlogitaria", "sm_hypakoe", "sm_stepenna", "sm_prokeimenon", "sm_gospel",
			"sm_after_gospel", "sm_ps50", "sm_canon", "sm_sedalen", "sm_kontakion", "sm_exapostilaria", "sm_praises",
			"sm_end_troparion", "sm_gospel_sticheron":
			ms, err := sundayMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ms...)
		case "sv_combined_lic", "sv_combined_glory_now", "sv_combined_aposticha", "sv_combined_troparia",
			"sv_combined_paremias", "sv_combined_litiya", "sv_combined_loaves":
			ss, err := sundayCombinedSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ss...)
		case "sv_lic", "sv_glory_now", "sv_prokeimenon_verses", "sv_aposticha":
			ss, err := sundayVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ss...)
		case "gv_lic", "gv_glory_now", "gv_paremias", "gv_litiya", "gv_aposticha", "gv_troparia":
			gs, err := greatVespersSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, gs...)
		case "lit_antiphon", "lit_entrance", "lit_troparia", "lit_trisagion", "lit_prokeimena", "lit_apostles",
			"lit_alleluia", "lit_gospels", "lit_kinonik", "lit_truly_meet":
			ls, err := liturgySlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, ls...)
		case "gm_troparia", "gm_sedalny", "gm_magnification", "gm_prokeimenon", "gm_gospel", "gm_ps50", "gm_canon",
			"gm_exapostilaria", "gm_praises", "gm_end_troparia", "gm_sedalen":
			gs, err := greatMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, gs...)
		case "ap_troparia", "ap_sedalny", "ap_magnificat", "ap_ps50", "ap_kontakion", "ap_canon", "ap_sedalen", "ap_exapostilaria", "ap_praises", "ap_end_troparia":
			as, err := apodosisMatinsSlot(sel, f)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			items = append(items, as...)
		case "lection":
			l, err := lection(f, sel.Part)
			if err != nil {
				return nil, fmt.Errorf("slot %s: %w", name, err)
			}
			ref := fmt.Sprintf("lect.%s.%d.%d", map[string]string{"apostle": "ap", "gospel": "gos"}[sel.Part], l.Week, int(l.Weekday))
			if sel.Kind == "announce" {
				ref += ".announce"
			}
			items = append(items, SlotItem{Ref: ref})
		case "none":
		default:
			return nil, fmt.Errorf("slot %s: unknown source %q", name, sel.From)
		}
	}
	return items, nil
}

// weekdayName is used in error messages.
func weekdayName(w time.Weekday) string { return w.String() }

// lection returns the ordinary reading of the day for part apostle|gospel.
func lection(f Facts, part string) (calendar.Lection, error) {
	if f.Day.Lections.Omitted {
		return calendar.Lection{}, fmt.Errorf("no ordinary readings on %v", f.Day.Date)
	}
	switch part {
	case "apostle":
		return f.Day.Lections.Apostle, nil
	case "gospel":
		return f.Day.Lections.Gospel, nil
	}
	return calendar.Lection{}, fmt.Errorf("lection part %q (apostle, gospel)", part)
}

// festalOdes: the odes are sung «в недели и праздники» (the Irmologion):
// on Sunday, at a feast of the Lord or of the Theotokos, in its forefeast and
// afterfeast, at a saint whose sign in the Typikon is red (the doxology,
// polyeleos, a saint's vigil, vigil: the great doxology sung) — the katavasia
// after every ode; with the black sign (six-fold: the doxology read) and
// without a sign after the 3rd, 6th, 8th, 9th.
func (f Facts) festalOdes() bool {
	if f.Day.Weekday == time.Sunday || f.Feast != nil || f.forefeastDay() {
		return true
	}
	for _, of := range f.Of {
		if strings.HasPrefix(of, "предпразднств") {
			return true
		}
	}
	// A polyeleos or vigil (great vespers), or the great doxology sung (the
	// red sign); the six-fold service (the black sign) reads the doxology.
	return len(mainMenaion(f, "gvespers.paremia")) > 0 || len(mainMenaion(f, "vespers.great")) > 0 ||
		f.greatDoxology()
}

// signRank orders the signs of the Typikon.
var signRank = map[string]int{"none": 0, "six_fold": 1, "doxology": 2, "polyeleos": 3, "saint_vigil": 4, "vigil": 5}

// redSign: the sign of the day is red (the doxology, polyeleos, saint's vigil,
// vigil); without the Typikon, the Menaion's «славословие великое».
func (f Facts) redSign() bool {
	menaion := firstMain(f, "matins.great_doxology") != ""
	if f.Sign == "" {
		return menaion
	}
	if signRank[f.Sign] >= signRank["doxology"] {
		return true
	}
	// A fore- or afterfeast has no sign of its own in the calendar: the
	// Menaion's «славословие великое» there.
	return menaion && f.inFeastPeriod()
}

// inFeastPeriod: the day is in the forefeast, afterfeast or apodosis of a
// twelve feast.
func (f Facts) inFeastPeriod() bool {
	if f.Feast != nil {
		return true
	}
	for _, of := range f.Of {
		if strings.HasPrefix(of, "предпразднств") || strings.HasPrefix(of, "попразднств") {
			return true
		}
	}
	return false
}

// greatDoxology: the great doxology is sung at matins (the red sign).
func (f Facts) greatDoxology() bool { return f.redSign() }

// praisesSung: the praises begin sung when the great doxology is sung
// (Sunday, a twelve feast, a polyeleos or vigil, the red sign); with the
// doxology read they are read.
func (f Facts) praisesSung() bool {
	return f.Day.Weekday == time.Sunday || f.Feast != nil && f.Feast.IsFeastDay(f.Day) ||
		len(mainMenaion(f, "gvespers.paremia")) > 0 || len(mainMenaion(f, "vespers.great")) > 0 || f.greatDoxology()
}

// psalmVerse: a psalm verse before the stichera, by the practice; ok is false
// when it is left out («сразу переходят к стиху предваряющему первую стихиру»).
func (f Facts) psalmVerse(ref string) (SlotItem, bool) {
	switch f.Psalmody {
	case "sung":
		return choir(ref), true
	case "read":
		return reader(ref), true
	}
	return SlotItem{}, false
}

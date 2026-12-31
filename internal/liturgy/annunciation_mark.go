package liturgy

import "fmt"

// March 25, Mark chapters from Great Monday through Bright Wednesday.
// Keep the day's anaphora, special hymns and readings, then combine the
// two orders at their common points.
func annMarkLiturgy(f Facts, slots map[string][]SlotItem) error {
	if !annunciationDay(f) {
		return fmt.Errorf("annunciation order on %s, outside the feast", f.TriodionDay)
	}
	o := f.Day.PaschaOffset
	if o < 0 {
		n := 5
		if o == -2 || o == -1 {
			n = 6
		}
		st := numbered(f.Triodion, "vespers.lic.sticheron.")
		glory := f.Triodion["vespers.lic.glory"]
		if glory == "" {
			glory = f.Triodion["vespers.lic.glory_now"]
		}
		if len(st) < n || (o == -1 && len(st) != 8) || glory == "" {
			return fmt.Errorf("%s: incomplete stichera for Annunciation", f.TriodionDay)
		}
		if o == -1 {
			// Four resurrectional and four of Saturday (the first twice) in
			// the uncombined order: three of each, the Saturday's three
			// different ones (Богослужебные указания, 7 апреля 2018).
			st = append(append([]string{}, st[:3]...), st[4], st[6], st[7])
		}
		var fest []string
		for i := 1; i <= 3; i++ {
			fest = append(fest, fmt.Sprintf("%slent.lic.%d", annFeast, i))
		}
		hymns := append(append([]string{}, st[:n]...), fill(fest, 10-n)...)
		slots["eve_lord_i_call"] = append(licWithVerses(f, hymns), annEnding(glory, annFeast+"vespers.lic.glory_now")...)
		if o == -3 || o == -2 {
			for i := 1; i <= 2; i++ {
				id := fmt.Sprintf("%slent.paremia.%d", annFeast, i)
				slots["eve_readings"] = append(slots["eve_readings"], litanist("lit.wisdom"), reader(id+".title"), litanist("lit.let_us_attend"), reader(id))
			}
		}
		if o <= -4 {
			slots["gospels"] = append(slots["gospels"], litanist("lect."+f.TriodionDay+".vespers.gospel"))
			return nil
		}
	} else {
		t := SlotItem{Ref: risenTroparion, Repeat: 3, Performer: Choir}
		if o == 0 {
			slots["troparia"] = []SlotItem{t, choir("common.glory"), choir(annTroparion), choir("common.and_now"), choir(paschal + "kontakion")}
		} else {
			slots["troparia"] = []SlotItem{t, choir(annTroparion), choir("common.glory"), choir(paschal + "kontakion"), choir("common.and_now"), choir(f.Feast.Kontakion)}
		}
	}
	for _, name := range []string{"prokeimena", "apostles", "alleluia", "gospels", "kinonik"} {
		if name == "kinonik" && o == -3 || name == "alleluia" && o == -1 {
			continue
		}
		feast, err := liturgySlot(SlotSelector{From: "lit_" + name, Part: "feast"}, f)
		if err != nil {
			return err
		}
		day := slots[name]
		if len(day) == 0 || len(feast) == 0 {
			return fmt.Errorf("Annunciation: no %s on %s", name, f.TriodionDay)
		}
		if name == "kinonik" {
			if o == -2 {
				slots[name] = feast
			} else {
				slots[name] = append(day[:len(day)-1], feast...)
			}
			continue
		}
		if o == -2 && name == "gospels" {
			day = day[:len(day)-1]
		} // final response belongs to the liturgy template
		a, b := day, feast
		if o == -2 || o > 0 {
			a, b = b, a
		}
		switch name {
		case "prokeimena":
			b = once(b)
		case "alleluia":
			b = alleluiaVerse(b)
		default:
			b = readingTexts(b)
		}
		slots[name] = append(a, b...)
	}
	return nil
}

func annMarkHours(f Facts, service string, slots map[string][]SlotItem) {
	o := f.Day.PaschaOffset
	switch {
	case o <= -4:
		if HourPosition(service)%2 == 1 {
			slots["kontakion"] = []SlotItem{choir("tp." + f.TriodionDay + ".kontakion")}
		}
	case o == -2:
		if service == "first_hour" {
			slots["troparion_first"] = []SlotItem{reader(annTroparion)}
			slots["kontakion"] = []SlotItem{reader(f.Feast.Kontakion)}
			return
		}
		slots["troparion_first"] = slots["troparion"]
		slots["troparion"] = []SlotItem{reader(annTroparion)}
		slots["kontakion"] = append(slots["kontakion"], reader("common.glory_now"), reader(f.Feast.Kontakion))
	default:
		slots["troparion_first"] = []SlotItem{reader(annTroparion)}
		if HourPosition(service)%2 == 1 {
			slots["kontakion"] = []SlotItem{reader(f.Feast.Kontakion)}
		}
	}
}

// On Kyriopascha the Gospel follows ode six. On Bright Monday–Wednesday
// it follows the polyeleos, before the combined canon.
func annBrightMatins(f Facts, slots map[string][]SlotItem) error {
	o := f.Day.PaschaOffset
	for _, name := range []string{"prokeimenon", "gospel", "magnification"} {
		items, err := greatMatinsSlot(SlotSelector{From: "gm_" + name, Part: "feast"}, f)
		if err != nil {
			return err
		}
		slots[name] = items
	}
	slots["sedalny_p"] = []SlotItem{choir(annVigil + "sedalen.3"), reader("common.glory_now"), choir(annVigil + "sedalen.now")}
	slots["after_3"] = []SlotItem{choir(paschal + "kontakion"), reader(paschal + "ikos")}
	if o == 0 {
		slots["after_3"] = append(slots["after_3"], choir(paschal+"hypakoe"))
	} else {
		slots["after_3"] = append(slots["after_3"], choir(annFeast+"matins.sedalen.1"))
	}
	slots["after_6"] = []SlotItem{choir(f.Feast.Kontakion), reader(annFeast + "matins.ikos.1")}
	for _, ode := range []int{1, 3, 4, 5, 6, 7, 8, 9} {
		b := fmt.Sprintf("%sode.%d.", paschal, ode)
		n := 6
		if o == 0 {
			n = 8
		}
		items := []SlotItem{reader(fmt.Sprintf("ch.canon.ode.%d", ode))}
		hymns := []string{b + "troparion.1", b + "troparion.2"}
		if ode == 4 || ode == 7 || ode == 8 {
			hymns = append(hymns, b+"troparion.3")
		}
		for i, t := range append([]string{b + "irmos", b + "irmos"}, fill(hymns, n-2)...) {
			ref := paschal + "refrain"
			if ode == 9 {
				ref = fmt.Sprintf("%smagnify.%d", paschal, 1+i)
			}
			if ode == 9 || i >= 2 {
				items = append(items, choir(ref))
			}
			items = append(items, choir(t))
		}
		fest, err := festalCanon(f, fmt.Sprint(ode), true)
		if err != nil {
			return err
		}
		if len(fest) < 4 {
			return fmt.Errorf("Annunciation: incomplete ode %d", ode)
		}
		if ode != 9 {
			items = append(items, choir(fest[1].Ref))
		}
		for _, item := range fest[1:] {
			if item.Ref == "ch.canon.katavasia" {
				break
			}
			items = append(items, item)
		}
		kat := fest[len(fest)-1].Ref
		if o == 0 {
			items = append(items, choir(b+"irmos"), choir(kat))
			kat = b + "irmos"
		}
		slots[fmt.Sprintf("ode_%d", ode)] = append(items, reader("ch.canon.katavasia"), choir(kat), SlotItem{Ref: risenTroparion, Repeat: 3, Performer: Choir})
	}
	n := 3
	if o == 0 {
		n = 4
	}
	var praises []SlotItem
	for i, v := range praisesVerses[len(praisesVerses)-2*n:] {
		id := fmt.Sprintf("%spraise.%d.%d", paschal, o, i+1)
		if i >= n {
			id = fmt.Sprintf("%spraises.%d", annVigil, i-n+1)
		}
		praises = append(praises, reader(v), choir(id))
	}
	slots["praises"] = praises
	return nil
}

// annGreatFridayVespers: the Annunciation on Great Saturday, Great Friday's
// vespers (Типикон, гл. 48, «аще случится в субботу великую»: «на гдси
// воззвах: стихиры самогласны дне на 6, и праздника на 4. Слава, дне: И
// ныне, праздника… прокимен, и чтение дне, и праздника 5… на стиховне
// стихиры дне… Слава, праздника: И ныне, дне… тропарь праздника: Слава, и
// ныне, Благообразный иосиф»). The feast's stichera those of its great
// vespers, «Совет превечный» twice; its readings in the order of a Lenten
// Saturday: Exodus, Proverbs, Genesis, Ezekiel, Proverbs (Богослужебные
// указания, 6 апреля 2018).
func annGreatFridayVespers(f Facts, slots map[string][]SlotItem) error {
	st := numbered(f.Triodion, "vespers.lic.sticheron.")
	glory, now := f.Triodion["vespers.lic.glory"], f.Triodion["vespers.aposticha.glory_now"]
	if len(st) < 6 || glory == "" || now == "" {
		return fmt.Errorf("%s: incomplete vespers for the Annunciation", f.TriodionDay)
	}
	k := annFeast + "vespers.lic.sticheron."
	hymns := append(append([]string{}, st[:6]...), k+"1", k+"1", k+"2", k+"3")
	slots["lord_i_call"] = append(licWithVerses(f, hymns), annEnding(glory, annFeast+"vespers.lic.glory_now")...)
	for _, n := range []int{4, 5, 1, 2, 3} {
		id := fmt.Sprintf("%svigil.paremia.%d", annFeast, n)
		slots["paremias"] = append(slots["paremias"], litanist("lit.wisdom"), reader(id+".title"), litanist("lit.let_us_attend"), reader(id))
	}
	ap := slots["aposticha"]
	if len(ap) < 2 || ap[len(ap)-2].Ref != "common.glory_now" {
		return fmt.Errorf("%s: no «Слава, и ныне» at the aposticha", f.TriodionDay)
	}
	slots["aposticha"] = append(ap[:len(ap)-2:len(ap)-2], annEnding(annFeast+"vespers.aposticha.glory_now", now)...)
	slots["troparia"] = []SlotItem{choir(annTroparion), reader("common.glory_now"), choir(f.Triodion["vespers.troparion.1"])}
	return nil
}

package orthlib

import (
	"strings"
	"testing"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/hip"
)

func TestRussianSaintsTexts(t *testing.T) {
	units, err := ImportRussianSaints(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"troparion": "якоже плод красный", "prok": "стым, иже", "kinonik": "блговолит", "psalm.1": "благо есть", "ode.9.troparion.7": "о троце", "ode.9.troparion.8": "о дво", "alleluia.1": "бже, ушима"}
	for _, u := range units {
		s, _ := hip.Plain(u.Body)
		k := strings.TrimPrefix(u.ID, "me.russian_saints.")
		if s == "" || !strings.HasPrefix(s, want[k]) {
			t.Errorf("%s: %.60s", k, s)
		}
		delete(want, k)
	}
	if len(want) > 0 {
		t.Fatal(want)
	}
}

func TestRussianSaintsGospel(t *testing.T) {
	units, _, err := ImportZachala(extractedRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	var full, short string
	for _, u := range units {
		switch u.ID {
		case "lect.zach.mt.10":
			full = u.Body
		case "lect.zach.mt.10.beatitudes":
			short = u.Body
		}
	}
	if short == "" || !strings.HasPrefix(full, short) || short == full {
		t.Fatal("expected Mt 4:25–5:12 without 5:13")
	}
}

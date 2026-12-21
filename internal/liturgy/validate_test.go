package liturgy

import (
	"errors"
	"testing"
)

func TestValidate(t *testing.T) {
	g := &Generator{DataDir: "../../data", Planner: &Planner{Temples: &Temples{List: []*Temple{{ID: "nicholas"}}}}}
	ok := Request{Service: "matins", Lang: "cu", Lang2: "en", Mode: "kliros", Params: Params{Temple: "nicholas", Psalmody: "sung"}}
	if err := g.Validate(ok); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Request){
		"service":      func(r *Request) { r.Service = "../i18n/cu" },
		"mode":         func(r *Request) { r.Mode = "deacon" },
		"empty lang":   func(r *Request) { r.Lang = "" },
		"unknown lang": func(r *Request) { r.Lang2 = "fr" },
		"path in lang": func(r *Request) { r.Lang = "../rules/matins" },
		"temple":       func(r *Request) { r.Params.Temple = "nowhere" },
		"psalmody":     func(r *Request) { r.Params.Psalmody = "loud" },
	} {
		r := ok
		change(&r)
		var input *InputError
		if err := g.Validate(r); !errors.As(err, &input) {
			t.Errorf("%s: got %v, want an InputError", name, err)
		}
	}
}

func TestDataNamesAreNotPaths(t *testing.T) {
	if _, err := LoadLang("../../data", "../rules/matins"); err == nil {
		t.Error("LoadLang followed a path")
	}
	if _, err := LoadTemplate("../../data", "../i18n/cu"); err == nil {
		t.Error("LoadTemplate followed a path")
	}
	if _, err := LoadTemplate("../../data", "_usual_beginning"); err != nil {
		t.Error(err)
	}
}

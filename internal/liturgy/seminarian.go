package liturgy

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type studyGuide struct {
	during  map[string]string // prayer ID to concurrent litany ID in the order with a deacon
	labels  map[string]string // the captions of the page (seminarian.yaml, _labels)
	notes   map[string]string
	actions map[string]ritualAction
}

// studyLabels are the captions the page templates use.
var studyLabels = []string{"title", "caveat", "source", "pages", "note", "secret", "during"}

// isStudy: the mode adds the study guide (notes, movements, secret prayers).
func isStudy(m Mode) bool { return m.Name() == Seminarian.Name() }

type ritualAction struct {
	Prayer string
	Title  string
	Pages  string
	Steps  []ritualStep
}

type ritualStep struct {
	Who  string
	Text string
	When string
}

func (s ritualStep) applies(p Params) bool {
	switch s.When {
	case "any":
		return true
	case "deacon":
		return p.Priest && p.Deacon
	case "solo":
		return p.Priest && !p.Deacon
	case "":
		return p.Priest
	default:
		return false
	}
}

// Notes introduce the service. Movements belong to a particular order of
// service, so they are indexed by the actual template, then by node ID.
func loadStudyGuide(dir, template string, plan *Plan) (studyGuide, error) {
	var notes map[string]map[string]string
	var actions map[string]map[string]ritualAction
	for file, dest := range map[string]any{"seminarian.yaml": &notes, "seminarian-actions.yaml": &actions} {
		path := filepath.Join(dir, file)
		b, err := os.ReadFile(path)
		if err != nil {
			return studyGuide{}, err
		}
		if err := yaml.Unmarshal(b, dest); err != nil {
			return studyGuide{}, fmt.Errorf("%s: %w", path, err)
		}
	}
	labels := notes["_labels"]
	for _, k := range studyLabels {
		if labels[k] == "" {
			return studyGuide{}, fmt.Errorf("seminarian.yaml: _labels.%s is missing", k)
		}
	}
	guide := studyGuide{during: map[string]string{}, labels: labels, notes: notes[plan.Service], actions: map[string]ritualAction{}}
	for id, a := range actions[template] {
		var steps []ritualStep
		for _, s := range a.Steps {
			if s.applies(plan.Params) {
				steps = append(steps, s)
			}
		}
		if len(steps) > 0 {
			a.Steps = steps
			guide.actions[id] = a
			if a.Prayer != "" && plan.Params.Deacon {
				guide.during[a.Prayer] = id
			}
		}
	}
	return guide, nil
}

package orthlib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"gopkg.in/yaml.v3"

	"github.com/n0where3an/orthodoxy-liturgical-service/internal/corpus"
)

// The local services: saints that the Menaion of orthlib.ru lacks. The
// manifest (data/menaion/services.yaml) names the files and their sources;
// the texts are read from a local copy. Their keys me.MM.DDm.* are kept out
// of the ordinary day (liturgy.MenaionFacts).
var reLocalService = regexp.MustCompile(`^me\.((?:0[1-9]|1[0-2])\.((?:0[1-9]|[12]\d|3[01])m))$`)

type localManifest struct {
	Sources  []ManifestSource `yaml:"sources"`
	Services []struct {
		Service string `yaml:"service"`
		File    string `yaml:"file"`
		Source  string `yaml:"source"`
	} `yaml:"services"`
}

// ImportLocalMenaion parses the services of the manifest found in dir. A
// missing file is a warning: its service is skipped.
func ImportLocalMenaion(manifest, dir string) ([]corpus.Source, []corpus.Unit, []string, error) {
	b, err := os.ReadFile(manifest)
	if err != nil {
		return nil, nil, nil, err
	}
	var m localManifest
	if err := yaml.Unmarshal(b, &m); err != nil {
		return nil, nil, nil, fmt.Errorf("%s: %w", manifest, err)
	}
	known := map[string]bool{}
	for _, s := range m.Sources {
		if s.License == "" {
			return nil, nil, nil, fmt.Errorf("%s: source %s has no license", manifest, s.ID)
		}
		known[s.ID] = true
	}
	sources := (&Manifest{Sources: m.Sources}).SourceRecords()
	var units []corpus.Unit
	var warnings []string
	seen := map[string]bool{}
	for _, s := range m.Services {
		key := reLocalService.FindStringSubmatch(s.Service)
		switch {
		case key == nil:
			return nil, nil, nil, fmt.Errorf("%s: service %q: want me.MM.DDm", manifest, s.Service)
		case seen[s.Service]:
			return nil, nil, nil, fmt.Errorf("%s: duplicate service %s", manifest, s.Service)
		case !known[s.Source]:
			return nil, nil, nil, fmt.Errorf("%s: %s: unknown source %q", manifest, s.Service, s.Source)
		}
		seen[s.Service] = true
		path := filepath.Join(dir, s.File)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			warnings = append(warnings, fmt.Sprintf("%s: no file %s, the service is skipped", s.Service, path))
			continue
		}
		d, err := LoadDoc(path)
		if err != nil {
			return nil, nil, nil, err
		}
		us, err := parseDayDoc(d, path, s.Service, key[2])
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		if !hasUnit(us, s.Service+".troparion.1") {
			warnings = append(warnings, s.Service+": "+warnNoTroparion)
		}
		for i := range us {
			us[i].SourceID = s.Source
		}
		units = append(units, us...)
	}
	return sources, units, warnings, nil
}

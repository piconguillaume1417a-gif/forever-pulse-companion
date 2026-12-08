package i18n

import (
	"reflect"
	"strings"
	"testing"
)

// Les textes Linux couvrent les neuf langues, les mêmes clés partout, et gardent
// les verbes de format du texte Windows qu'ils remplacent.
func TestTextesHorsWindows(t *testing.T) {
	ref := textesHorsWindows[EN]
	if len(ref) == 0 {
		t.Fatal("table anglaise hors Windows vide")
	}
	for _, g := range langues {
		lt, ok := textesHorsWindows[g.code]
		if !ok {
			t.Errorf("%s : langue absente des textes hors Windows", g.code)
			continue
		}
		for k := range ref {
			if lt[k] == "" {
				t.Errorf("%s/%s : texte hors Windows manquant", g.code, k)
			}
		}
		for k, s := range lt {
			win, ok := g.textes[k]
			if !ok {
				t.Errorf("%s/%s : clé inconnue des textes Windows", g.code, k)
				continue
			}
			if _, ok := ref[k]; !ok {
				t.Errorf("%s/%s : clé absente de l'anglais hors Windows", g.code, k)
			}
			a, pa := arguments(win)
			b, pb := arguments(s)
			if !reflect.DeepEqual(a, b) || pa != pb {
				t.Errorf("%s/%s : verbes %v ≠ texte Windows %v", g.code, k, b, a)
			}
			if strings.Contains(s, "Windows") {
				t.Errorf("%s/%s : nomme encore Windows : %q", g.code, k, s)
			}
		}
	}
	for k, s := range textesHorsWindows[KO] {
		if m := particuleVariable.FindString(s); m != "" {
			t.Errorf("ko/%s : particule variable après un paramètre (%q)", k, m)
		}
		for _, mot := range latin.FindAllString(verbe.ReplaceAllString(s, " "), -1) {
			if mot = strings.TrimRight(mot, "."); !latinPermis[mot] {
				t.Errorf("ko/%s : mot latin %q hors liste", k, mot)
			}
		}
	}
}

// appliquerHorsWindows remplace bien les textes, puis la table Windows revient.
func TestAppliquerHorsWindows(t *testing.T) {
	sauve := map[Lang]map[string]string{}
	for _, g := range langues {
		sauve[g.code] = map[string]string{}
		for k := range textesHorsWindows[g.code] {
			sauve[g.code][k] = g.textes[k]
		}
	}
	defer func() {
		for _, g := range langues {
			for k, s := range sauve[g.code] {
				g.textes[k] = s
			}
		}
		Set(FR)
	}()
	appliquerHorsWindows()
	Set(DE)
	if got := T("win.autostart"); got != textesHorsWindows[DE]["win.autostart"] {
		t.Fatalf("de/win.autostart = %q", got)
	}
}

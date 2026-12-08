//go:build linux && cgo

package webui

import "testing"

func TestMenuIDsAreStable(t *testing.T) {
	tray := NewTray()
	menu := &dbusMenu{t: tray}
	menu.t.Menu = func() []Item {
		return []Item{{Key: "open", Label: "Open"}, {Key: "quit", Label: "Quit"}}
	}
	menu.renouveler()
	menu.mu.Lock()
	idOpen := menu.cles["open"]
	idQuit := menu.cles["quit"]
	menu.mu.Unlock()

	// Une ligne d'état apparaît : les identifiants des actions ne bougent pas.
	menu.t.Menu = func() []Item {
		return []Item{{Key: "status", Label: "Status"}, {Key: "open", Label: "Open"}, {Key: "quit", Label: "Quit"}}
	}
	menu.renouveler()
	menu.mu.Lock()
	defer menu.mu.Unlock()
	if menu.cles["open"] != idOpen || menu.cles["quit"] != idQuit {
		t.Fatalf("identifiants déplacés : %v %v", menu.cles["open"], menu.cles["quit"])
	}
	if idOpen == idQuit {
		t.Fatal("identifiants dupliqués")
	}
}

func TestPixmapsAreARGB32(t *testing.T) {
	for _, ps := range [][]pixmap{pixmapsPour(0), pixmapsPour(1), pixmapsPour(2)} {
		if len(ps) != 4 {
			t.Fatalf("tailles = %d", len(ps))
		}
		for _, p := range ps {
			if len(p.Data) != int(p.Width*p.Height*4) {
				t.Fatalf("%dx%d : %d octets", p.Width, p.Height, len(p.Data))
			}
		}
	}
}

// rc.18 : la liste des langues est un sous-menu ; GetLayout le sert par son
// identifiant et coupe la profondeur demandée.
func TestSousMenuLangues(t *testing.T) {
	menu := &dbusMenu{t: &Tray{}}
	menu.t.Menu = func() []Item {
		return []Item{
			{Key: "open", Label: "Open", Action: func() {}},
			{Key: "language", Label: "Language", Sous: []Item{
				{Key: "language-en", Label: "English", Radio: true, Checked: true, Action: func() {}},
				{Key: "language-fr", Label: "Français", Radio: true, Action: func() {}},
			}},
		}
	}
	menu.renouveler()
	idLangue := menu.cles["language"]
	idFR := menu.cles["language-fr"]
	_, racine, _ := menu.GetLayout(0, 1, nil)
	if len(racine.Children) != 2 {
		t.Fatalf("racine : %d enfants", len(racine.Children))
	}
	if c := racine.Children[1].Value().(dbusLayout); len(c.Children) != 0 {
		t.Fatalf("profondeur 1 : le sous-menu ne doit pas être servi (%d)", len(c.Children))
	}
	_, sous, _ := menu.GetLayout(idLangue, -1, nil)
	if sous.ID != idLangue || len(sous.Children) != 2 {
		t.Fatalf("sous-menu : %+v", sous)
	}
	if v := proprietes(menu.ids[idLangue])["children-display"].Value(); v != "submenu" {
		t.Fatalf("children-display = %v", v)
	}
	p := proprietes(menu.ids[idFR])
	if p["toggle-type"].Value() != "radio" || p["toggle-state"].Value() != int32(0) {
		t.Fatalf("Français : %v", p)
	}
}

package vue

import (
	"strconv"
	"strings"
	"testing"

	"wowsync/internal/i18n"
)

func modeles() []Modele {
	p := []Portee{{"4619-PVP-Alliance", 51767, "18/09/2026"}, {"4619-PVP-Horde", 12, "21/09/2026"}}
	var out []Modele
	out = append(out, Modele{Version: "0.6.0"}) // démarrage
	for i, code := range []string{"allsent", "pending", "notoken", "token", "schema", "source", "body", "rejected"} {
		m := Modele{Pret: true, Code: code, Message: "message", Couleur: i % 3, Envoyes: 546, Attente: 5,
			Refuses: 2, DernierEnvoi: "x", Version: "0.6.0", Portees: p[:i%3]}
		m.Dossier, m.DossierEtat = `C:\Program Files (x86)\World of Warcraft`, i%3
		out = append(out, m)
	}
	out = append(out, Modele{Pret: true, Code: "allsent", Dossier: `E:\Un dossier très long\Jeux installés ailleurs\Battle.net\World of Warcraft`, DossierEtat: DossierAbsent})
	var six []Portee
	for i := 0; i < 6; i++ {
		six = append(six, Portee{"s", i, "d"})
	}
	out = append(out, Modele{Pret: true, Code: "allsent", Portees: six})
	out = append(out, Modele{Pret: true, Code: "pending", Message: "Auction prices pending", Auctions: true, AuctionSent: 5000, AuctionPending: 2994, AuctionUnproven: 31, Details: []string{"Synthetic auction error"}, Portees: six})
	out = append(out, Modele{Pret: true, Code: "notoken", Connection: i18n.T("connect.pending", "ABCD1234"), Version: "0.9.0-rc.1"})
	out = append(out, Modele{Pret: true, Code: "allsent", Connection: i18n.T("connect.connected", "synthetic@example.invalid"), Version: "0.9.0-rc.1"})
	out = append(out, Modele{Pret: true, Code: "token", Connection: i18n.T("connect.compare"), ConnectionCode: "ABCD1234", Version: "0.10.0-rc.4"})
	return out
}

// Chaque texte existe dans les deux langues, chaque zone tient dans la fenêtre et
// deux zones cliquables ne se chevauchent pas.
func TestMiseEnPage(t *testing.T) {
	defer i18n.Set(i18n.FR)
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		for _, th := range []Theme{Clair(), Sombre()} {
			for _, m := range modeles() {
				ops, zones, w, h := Construire(m, Interaction{Survol: -1, Appui: -1, Focus: Envoyer, FocusVisible: true}, th)
				if w != Largeur || h != HauteurModele(m) {
					t.Fatalf("taille %d×%d", w, h)
				}
				for _, o := range ops {
					if o.Genre == OpTexte && strings.Contains(o.Texte, ".") && !strings.Contains(o.Texte, " ") &&
						strings.IndexAny(o.Texte, "0123456789") < 0 && !Large(o.Texte) {
						t.Errorf("%s : texte manquant %q", l, o.Texte)
					}
					r := o.R
					if o.Vide {
						r = r.Agrandi(-3)
					}
					if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
						t.Errorf("%s %s : opération hors fenêtre %+v", l, m.Code, o)
					}
				}
				vus := map[int]bool{}
				for i, a := range zones {
					if vus[a.ID] {
						t.Errorf("zone %d en double", a.ID)
					}
					vus[a.ID] = true
					if a.Bulle == "" || strings.HasPrefix(a.Bulle, "tip.") {
						t.Errorf("%s : infobulle manquante pour %d (%q)", l, a.ID, a.Bulle)
					}
					for _, b := range zones[i+1:] {
						if a.R.X < b.R.X+b.R.W && b.R.X < a.R.X+a.R.W && a.R.Y < b.R.Y+b.R.H && b.R.Y < a.R.Y+a.R.H {
							t.Errorf("zones %d et %d se chevauchent", a.ID, b.ID)
						}
					}
				}
				for _, id := range []int{Envoyer, Installations, Journal, Page, Dossier, Demarrage, Effacer, Desinstaller, Reduire, Quitter, Langue} {
					if !vus[id] {
						t.Errorf("commande %d absente", id)
					}
				}
			}
		}
	}
}

// Sans jeton, « Connecter » passe en premier (bouton en couleur, premier
// dans l'ordre de Tab).
func TestActionUtileEnPremier(t *testing.T) {
	_, z, _, _ := Construire(Modele{Pret: true, Code: "notoken"}, Interaction{}, Clair())
	if z[0].ID != Page {
		t.Fatalf("première zone %d", z[0].ID)
	}
	_, z, _, _ = Construire(Modele{Pret: true, Code: "allsent"}, Interaction{}, Clair())
	if z[0].ID != Envoyer {
		t.Fatalf("première zone %d", z[0].ID)
	}
}

func TestNombre(t *testing.T) {
	defer i18n.Set(i18n.FR)
	i18n.Set(i18n.FR)
	if Nombre(51767) != "51 767" || Nombre(12) != "12" || Nombre(1234567) != "1 234 567" {
		t.Fatal(Nombre(51767), Nombre(1234567))
	}
	i18n.Set(i18n.EN)
	if Nombre(51767) != "51,767" {
		t.Fatal(Nombre(51767))
	}
	i18n.Set(i18n.KO)
	if Nombre(51767) != "51,767" || Nombre(-1234567) != "-1,234,567" {
		t.Fatal(Nombre(51767), Nombre(-1234567))
	}
}

// Le sélecteur est un seul bouton, de même place dans toutes les langues, qui
// montre la langue choisie écrite dans sa propre langue.
func TestSelecteurDeLangue(t *testing.T) {
	defer i18n.Set(i18n.FR)
	var place Rect
	for k, l := range i18n.Toutes {
		i18n.Set(l)
		ops, zones, _, _ := Construire(Modele{Pret: true, Code: "allsent"}, Interaction{Survol: -1, Appui: -1}, Clair())
		var r Rect
		n := 0
		for _, z := range zones {
			if z.ID == Langue {
				r, n = z.R, n+1
				if !strings.HasPrefix(z.Bulle, i18n.Nom(l)) || (l != i18n.EN) != strings.Contains(z.Bulle, "(Language)") {
					t.Errorf("%s : infobulle %q", l, z.Bulle)
				}
			}
			if z.ID == LangueFR || z.ID == LangueEN || z.ID == LangueKO {
				t.Errorf("%s : ancienne case %d", l, z.ID)
			}
		}
		if n != 1 {
			t.Fatalf("%s : %d boutons de langue", l, n)
		}
		if k == 0 {
			place = r
		} else if r != place {
			t.Errorf("%s : le bouton bouge (%+v ≠ %+v)", l, r, place)
		}
		trouve := false
		for _, o := range ops {
			if o.Genre == OpTexte && o.Texte == i18n.Nom(l) {
				trouve = true
				if LargeurTexte(o.Texte, o.Taille) > o.R.W || o.R.X < r.X || o.R.X+o.R.W > r.X+r.W {
					t.Errorf("%s : « %s » déborde : %+v dans %+v", l, o.Texte, o.R, r)
				}
			}
		}
		if !trouve {
			t.Errorf("%s : nom de la langue absent", l)
		}
	}
}

func portees(n int) []Portee {
	var p []Portee
	for i := 0; i < n; i++ {
		p = append(p, Portee{"EU-" + strconv.Itoa(i), 1000 + i, "18/09/2026"})
	}
	return p
}

// Repliée, la liste montre 3 périmètres et la ligne « + N autres · Tout afficher » ;
// dépliée, tous les périmètres et « Afficher moins ». Peu de périmètres : pas de ligne.
func TestPorteesDepliables(t *testing.T) {
	defer i18n.Set(i18n.FR)
	i18n.Set(i18n.FR)
	noms := func(m Modele) (vus []string, bas Zone) {
		ops, zones, _, _ := Construire(m, Interaction{Survol: -1, Appui: -1}, Clair())
		for _, o := range ops {
			if o.Genre == OpTexte && strings.HasPrefix(o.Texte, "EU-") {
				vus = append(vus, o.Texte)
			}
		}
		for _, z := range zones {
			if z.ID == Autres {
				bas = z
			}
		}
		return
	}
	m := Modele{Pret: true, Code: "allsent", Portees: portees(4)}
	if v, bas := noms(m); len(v) != 4 || bas.ID != 0 || m.Depliable() {
		t.Fatal("4 périmètres tiennent sans ligne de bas de liste", v)
	}
	m.Portees = portees(9)
	v, bas := noms(m)
	if len(v) != MaxPortees-1 || bas.ID != Autres || bas.Info || !strings.Contains(bas.Bulle, "EU-8") {
		t.Fatalf("repliée : %v %+v", v, bas)
	}
	hRepliee := HauteurModele(m)
	m.PorteesOuvertes = true
	v, bas = noms(m)
	if len(v) != 9 || bas.ID != Autres || HauteurModele(m) != hRepliee+6*28 {
		t.Fatalf("dépliée : %v, hauteur %d (repliée %d)", v, HauteurModele(m), hRepliee)
	}
	// Écran trop petit : la liste montre PorteesMax lignes et défile.
	m.PorteesMax = 6
	v, _ = noms(m)
	if len(v) != 6 || v[0] != "EU-0" || HauteurModele(m) != hRepliee+3*28 {
		t.Fatal("limite d'écran", v)
	}
	if m.DefilerPortees(-1) != 0 || m.DefilerPortees(2) != 2 || m.DefilerPortees(50) != 3 {
		t.Fatal("bornes du défilement", m.DefilerPortees(50))
	}
	m.PorteesDebut = 3
	v, _ = noms(m)
	if len(v) != 6 || v[0] != "EU-3" || v[5] != "EU-8" {
		t.Fatal("défilement", v)
	}
	m.PorteesDebut = 99 // la liste a rétréci : la fenêtre reste bornée
	if v, _ = noms(m); len(v) != 6 || v[5] != "EU-8" {
		t.Fatal("début hors liste", v)
	}
	// Jamais moins de MinPorteesOuvertes lignes, même si l'écran le demande.
	m.PorteesMax = 1
	if v, _ = noms(m); len(v) != MinPorteesOuvertes {
		t.Fatal("minimum", v)
	}
	// LignesPossibles : la fenêtre dépliée tient dans la hauteur donnée.
	m.PorteesMax, m.PorteesDebut = 0, 0
	m.Portees = portees(40)
	for _, hMax := range []int{700, 900, 1400} {
		m.PorteesMax = LignesPossibles(m, hMax)
		if h := HauteurModele(m); h > hMax && m.PorteesMax > MinPorteesOuvertes {
			t.Errorf("hMax %d : %d lignes, hauteur %d", hMax, m.PorteesMax, h)
		}
	}
}

// En coréen et en chinois, chaque libellé d'une ligne tient dans sa case (estimation
// large : 1 cadratin par syllabe hangul ou idéogramme) ; seuls les textes de données
// (chemins, messages) peuvent finir en « … ». Toutes les langues sont mesurées avec
// les vraies polices par TestLibellesEntiersGDI (internal/winui).
func TestLibellesTiennentDansLaFenetre(t *testing.T) {
	defer i18n.Set(i18n.FR)
	for _, l := range []i18n.Lang{i18n.KO, i18n.ZH} {
		i18n.Set(l)
		donnees := map[string]bool{}
		ouverte := Modele{Pret: true, Code: "allsent", Portees: portees(30), PorteesOuvertes: true, PorteesMax: 8, PorteesDebut: 4}
		for _, m := range append(modeles(), ouverte) {
			donnees[m.Message], donnees[m.Dossier], donnees[m.DernierEnvoi], donnees[m.Connection] = true, true, true, true
			for _, p := range m.Portees {
				donnees[p.Nom] = true
			}
			ops, _, _, _ := Construire(m, Interaction{Survol: -1, Appui: -1}, Clair())
			for _, o := range ops {
				if o.Genre != OpTexte || o.Lignes || donnees[o.Texte] || o.Texte == "Forever Pulse Companion" || strings.HasPrefix(o.Texte, "v") {
					continue
				}
				if w := LargeurTexte(o.Texte, o.Taille); w > o.R.W {
					t.Errorf("%s : %q (%d px estimés) dépasse sa case de %d px", l, o.Texte, w, o.R.W)
				}
			}
		}
	}
}

func TestLargeurTexte(t *testing.T) {
	if largeurLien("Effacer les données…") != len([]rune("Effacer les données…"))*13/2+4 {
		t.Error("estimation latine modifiée")
	}
	if LargeurTexte("한국어", 12) != 36 || !Coreen("Forever Pulse에 연결") || Coreen("Connect") {
		t.Error(LargeurTexte("한국어", 12))
	}
}

func TestMelange(t *testing.T) {
	if Melange(0x000000, 0xFFFFFF, 0.5) != 0x808080 || Melange(0x123456, 0x654321, 0) != 0x123456 {
		t.Fatal(Melange(0x000000, 0xFFFFFF, 0.5))
	}
}

// Installation neuve : le premier envoi sans jeton pose le blocage « token ».
// Une association en cours garde pourtant son code à l'écran ; hors association,
// le blocage s'affiche comme avant.
func TestConnexionGardeLeCodeMalgreLeBlocageJeton(t *testing.T) {
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		texte, code := Connexion("token", "pending", "ABCD1234")
		if code != "ABCD1234" || texte != i18n.T("connect.compare") {
			t.Fatalf("%s : code masqué (%q, %q)", l, texte, code)
		}
		if texte, code = Connexion("notoken", "pending", "ABCD1234"); code != "ABCD1234" {
			t.Fatalf("%s : code absent (%q)", l, texte)
		}
		if texte, code = Connexion("token", "", ""); texte != i18n.T("connect.revoked", "") || code != "" {
			t.Fatalf("%s : blocage hors association (%q)", l, texte)
		}
		if texte, code = Connexion("token", "connected", "synthetic@example.invalid"); texte != i18n.T("connect.revoked", "") || code != "" {
			t.Fatalf("%s : jeton refusé après association (%q)", l, texte)
		}
		if texte, code = Connexion("allsent", "network", ""); texte != i18n.T("connect.network", "") || code != "" {
			t.Fatalf("%s : état réseau (%q)", l, texte)
		}
	}
	i18n.Set(i18n.FR)
}

// Le bouton « Changer… » passe en couleur quand le jeu est introuvable.
func TestDossierIntrouvableEnCouleur(t *testing.T) {
	th := Clair()
	for _, c := range []struct {
		etat     int
		primaire bool
	}{{DossierAbsent, true}, {DossierSansLua, false}, {DossierPret, false}} {
		ops, zones, _, _ := Construire(Modele{Pret: true, Code: "allsent", Dossier: "D:/WoW", DossierEtat: c.etat}, Interaction{Survol: -1, Appui: -1}, th)
		var r Rect
		for _, z := range zones {
			if z.ID == Dossier {
				r = z.R
			}
		}
		if r.W == 0 {
			t.Fatal("bouton Dossier absent")
		}
		coul := false
		for _, o := range ops {
			if o.Genre == OpRect && o.R == r {
				coul = o.Couleur == th.Accent
			}
		}
		if coul != c.primaire {
			t.Errorf("état %d : bouton en couleur = %t", c.etat, coul)
		}
	}
}

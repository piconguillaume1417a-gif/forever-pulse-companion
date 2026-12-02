//go:build windows

package winui

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"wowsync/internal/i18n"
	"wowsync/internal/vue"
)

var (
	pGetTextFace       = gdi32.NewProc("GetTextFaceW")
	pGetGlyphIndices   = gdi32.NewProc("GetGlyphIndicesW")
	pGetDIBits         = gdi32.NewProc("GetDIBits")
	pCreateCompatDCTst = gdi32.NewProc("CreateCompatibleDC")
	pGdiFlush          = gdi32.NewProc("GdiFlush")
)

// Le texte coréen est dessiné en Malgun Gothic (police livrée avec Windows), qui a
// bien les syllabes affichées : pas de carré vide (« tofu »).
func TestPoliceCoreenne(t *testing.T) {
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	p := nouveauPeintre(96)
	defer p.liberer()
	texte := ""
	defer i18n.Set(i18n.FR)
	i18n.Set(i18n.KO)
	for _, k := range []string{"btn.connect", "btn.send", "win.autostart", "dir.title", "tip.dirpath", "hint.working", "st.allsent"} {
		texte += i18n.T(k)
	}
	texte += i18n.Court(i18n.KO)
	for _, gras := range []bool{false, true} {
		h := p.police(clePolice{taille: 13, gras: gras, coreen: true})
		old, _, _ := pSelectObject.Call(dc, h)
		var face [64]uint16
		pGetTextFace.Call(dc, uintptr(len(face)), uintptr(unsafe.Pointer(&face[0])))
		if got := windowsString(face[:]); got != "Malgun Gothic" {
			t.Errorf("gras=%t : police %q au lieu de Malgun Gothic", gras, got)
		}
		s := []uint16{}
		for _, r := range texte {
			if r < 0x10000 {
				s = append(s, uint16(r))
			}
		}
		idx := make([]uint16, len(s))
		pGetGlyphIndices.Call(dc, uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)), uintptr(unsafe.Pointer(&idx[0])), 1 /*GGI_MARK_NONEXISTING_GLYPHS*/)
		manque := 0
		for i, g := range idx {
			if g == 0xFFFF && s[i] != '\n' {
				manque++
			}
		}
		if manque > 0 {
			t.Errorf("gras=%t : %d caractères sans glyphe en Malgun Gothic", gras, manque)
		}
		pSelectObject.Call(dc, old)
	}
}

func windowsString(u []uint16) string {
	n := 0
	for n < len(u) && u[n] != 0 {
		n++
	}
	r := make([]rune, n)
	for i := 0; i < n; i++ {
		r[i] = rune(u[i])
	}
	return string(r)
}

// TestApercuGDI : avec WOWSYNC_APERCU_GDI=<dossier>, écrit en PNG la fenêtre
// dessinée par le vrai peintre (GDI, GDI+, ClearType), hors écran : aucune fenêtre,
// aucun Companion lancé, aucune donnée lue. Scènes synthétiques.
func TestApercuGDI(t *testing.T) {
	dir := os.Getenv("WOWSYNC_APERCU_GDI")
	if dir == "" {
		t.Skip("WOWSYNC_APERCU_GDI absent : rendu non demandé")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Comme le fil de l'interface : GDI garde ses opérations en lot par fil.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer i18n.Set(i18n.FR)
	jour := func(j int) string { return time.Date(2026, 9, j, 12, 0, 0, 0, time.UTC).Format(i18n.T("fmt.date")) }
	base := func() vue.Modele {
		portees := []vue.Portee{{Nom: "4619-PVP-Alliance", Total: 51767, Depuis: jour(18)}, {Nom: "4619-PVP-Horde", Total: 2310, Depuis: jour(21)}}
		return vue.Modele{Pret: true, Version: "0.10.0-rc.N", Demarrage: true, Envoyes: 546, Portees: portees,
			Dossier: "C:/Program Files (x86)/World of Warcraft", DossierEtat: vue.DossierPret,
			Details: []string{"synthétique"}}
	}
	type scene struct {
		nom   string
		lang  i18n.Lang
		th    vue.Theme
		m     func() vue.Modele
		inter vue.Interaction
	}
	aucune := vue.Interaction{Survol: -1, Appui: -1, Focus: -1}
	scenes := []scene{
		{"ko-01-tout-envoye-clair", i18n.KO, vue.Clair(), func() vue.Modele {
			m := base()
			m.Code, m.Message = "allsent", i18n.T("st.allsent")
			envoi := time.Date(2026, 9, 27, 15, 4, 0, 0, time.UTC).Format(i18n.T("fmt.datetime"))
			m.DernierEnvoi = i18n.T("st.lastsend", envoi, "12", vue.Nombre(3456))
			return m
		}, vue.Interaction{Survol: vue.Envoyer, Appui: -1, Focus: -1}},
		{"ko-02-en-attente-sombre", i18n.KO, vue.Sombre(), func() vue.Modele {
			m := base()
			m.Couleur, m.Code, m.Attente, m.Refuses = 1, "pending", 5, 2
			m.Message = i18n.T("st.pending", 5) + i18n.T("st.retry", "15:32")
			return m
		}, vue.Interaction{Survol: vue.Effacer, Appui: -1, Focus: -1, Occupe: map[int]bool{vue.Envoyer: true}}},
		{"ko-03-connexion-en-cours-clair", i18n.KO, vue.Clair(), func() vue.Modele {
			m := base()
			m.Couleur, m.Code, m.Message, m.Envoyes = 2, "notoken", i18n.T("st.notoken"), 0
			m.Connection, m.ConnectionCode = vue.Connexion("notoken", "pending", "0E26CF55")
			return m
		}, aucune},
		{"ko-04-connecte-sombre", i18n.KO, vue.Sombre(), func() vue.Modele {
			m := base()
			m.Code, m.Message = "working", i18n.T("st.working")
			m.Connection, _ = vue.Connexion("working", "connected", "synthetic@example.invalid")
			return m
		}, aucune},
		{"ko-05-dossier-introuvable-clair", i18n.KO, vue.Clair(), func() vue.Modele {
			m := base()
			m.Code, m.Message = "allsent", i18n.T("st.allsent")
			m.DossierEtat = vue.DossierAbsent
			return m
		}, vue.Interaction{Survol: vue.Langue, Appui: -1, Focus: -1}},
		{"ko-06-sans-lua-hdv-sombre", i18n.KO, vue.Sombre(), func() vue.Modele {
			m := base()
			m.Couleur, m.Code, m.Message = 1, "pending", i18n.T("st.auctionpending", 2994)
			m.DossierEtat, m.Auctions, m.AuctionSent, m.AuctionPending, m.AuctionUnproven = vue.DossierSansLua, true, 5000, 2994, 31
			return m
		}, aucune},
		{"ko-07-refus-six-portees-clair", i18n.KO, vue.Clair(), func() vue.Modele {
			m := base()
			m.Couleur, m.Code, m.Message, m.Refuses = 2, "body", i18n.T("st.body"), 3
			for i := 0; i < 4; i++ {
				m.Portees = append(m.Portees, vue.Portee{Nom: "4620-PVE-Horde", Total: 1234 * (i + 1), Depuis: jour(20)})
			}
			return m
		}, vue.Interaction{Survol: -1, Appui: -1, Focus: vue.Installations, FocusVisible: true}},
		{"ko-08-jeton-refuse-sombre", i18n.KO, vue.Sombre(), func() vue.Modele {
			m := base()
			m.Couleur, m.Code, m.Message = 2, "token", i18n.T("st.token")
			m.Connection, _ = vue.Connexion("token", "", "")
			return m
		}, aucune},
		{"ko-09-demarrage-clair", i18n.KO, vue.Clair(), func() vue.Modele {
			m := base()
			m.Pret, m.Portees, m.Demarrage = false, nil, false
			return m
		}, aucune},
		{"fr-01-tout-envoye-clair", i18n.FR, vue.Clair(), func() vue.Modele {
			m := base()
			m.Code, m.Message = "allsent", i18n.T("st.allsent")
			return m
		}, aucune},
		{"en-01-tout-envoye-sombre", i18n.EN, vue.Sombre(), func() vue.Modele {
			m := base()
			m.Code, m.Message = "allsent", i18n.T("st.allsent")
			return m
		}, vue.Interaction{Survol: vue.Langue, Appui: -1, Focus: -1}},
	}
	// rc.18 : chaque langue, liste de neuf périmètres repliée puis dépliée (survol de
	// « Tout afficher » / « Afficher moins »), et liste qui défile.
	for _, l := range i18n.Toutes {
		neuf := func() vue.Modele {
			m := base()
			m.Code, m.Message = "allsent", i18n.T("st.allsent")
			for i := 0; i < 7; i++ {
				m.Portees = append(m.Portees, vue.Portee{Nom: fmt.Sprintf("46%02d-PVE-Horde", 20+i), Total: 1234 * (i + 1), Depuis: jour(20)})
			}
			return m
		}
		survolBas := vue.Interaction{Survol: vue.Autres, Appui: -1, Focus: -1}
		scenes = append(scenes,
			scene{"rc18-" + string(l) + "-1-repliee", l, vue.Clair(), neuf, survolBas},
			scene{"rc18-" + string(l) + "-2-depliee", l, vue.Sombre(), func() vue.Modele {
				m := neuf()
				m.PorteesOuvertes = true
				return m
			}, survolBas},
			scene{"rc18-" + string(l) + "-3-defile", l, vue.Clair(), func() vue.Modele {
				m := neuf()
				m.PorteesOuvertes, m.PorteesMax, m.PorteesDebut = true, 6, 2
				return m
			}, vue.Interaction{Survol: vue.Langue, Appui: -1, Focus: -1}})
	}
	for _, dpi := range []int{96, 144} {
		for _, s := range scenes {
			i18n.Set(s.lang)
			ops, _, w, h := vue.Construire(s.m(), s.inter, s.th)
			img := rendre(t, dpi, w, h, ops)
			nom := filepath.Join(dir, fmt.Sprintf("%s-%dppp.png", s.nom, dpi))
			f, err := os.Create(nom)
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}

// rendre : peint les opérations dans une image en mémoire et la relit (GetDIBits).
func rendre(t *testing.T, dpi, wl, hl int, ops []vue.Op) image.Image {
	p := nouveauPeintre(dpi)
	defer p.liberer()
	w, h := p.d(wl), p.d(hl)
	ecran, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, ecran)
	dc, _, _ := pCreateCompatDCTst.Call(ecran)
	defer pDeleteDC.Call(dc)
	bmp, _, _ := pCreateCompatibleBmp.Call(ecran, uintptr(w), uintptr(h))
	defer pDeleteObject.Call(bmp)
	old, _, _ := pSelectObject.Call(dc, bmp)
	p.peindre(dc, w, h, ops)
	pGdiFlush.Call()
	pSelectObject.Call(dc, old)
	type entete struct {
		Size                         uint32
		Width, Height                int32
		Planes, BitCount             uint16
		Compression, SizeImage       uint32
		XPels, YPels, Used, Importnt int32
	}
	bi := struct {
		H   entete
		Pal [4]byte
	}{H: entete{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}}
	buf := make([]byte, w*h*4)
	if n, _, _ := pGetDIBits.Call(dc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), 0); int(n) != h {
		t.Fatalf("GetDIBits : %d lignes sur %d", n, h)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Set(i%w, i/w, color.RGBA{buf[i*4+2], buf[i*4+1], buf[i*4], 255})
	}
	return img
}

// Un texte de plusieurs lignes tient en entier dans sa case à chaque échelle de
// Windows : avec DT_EDITCONTROL, une dernière ligne partielle n'est pas dessinée
// (« Lancer au démarrage de W… » à 144 ppp, relevé par la vérification du coréen).
func TestLignesEntieresAChaqueEchelle(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer i18n.Set(i18n.FR)
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	modeles := []vue.Modele{
		{Pret: true, Code: "allsent", Message: "m", Demarrage: true, Dossier: "D:/WoW", DossierEtat: vue.DossierPret},
		{Pret: true, Code: "notoken", Message: "m", Dossier: "D:/WoW"},
		{Pret: true, Code: "working", Message: "m", Dossier: "D:/WoW"},
		{Pret: true, Code: "body", Message: "m", Dossier: "D:/WoW"},
		{Pret: false},
	}
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		ms := append([]vue.Modele{}, modeles...)
		c, code := vue.Connexion("notoken", "pending", "0E26CF55")
		ms = append(ms, vue.Modele{Pret: true, Code: "notoken", Connection: c, ConnectionCode: code},
			vue.Modele{Pret: true, Code: "token", Connection: i18n.T("connect.revoked", "")})
		for _, dpi := range []int{96, 120, 144, 168, 192} {
			p := nouveauPeintre(dpi)
			for _, m := range ms {
				ops, _, _, _ := vue.Construire(m, vue.Interaction{Survol: -1, Appui: -1, Focus: -1}, vue.Clair())
				for _, o := range ops {
					if o.Genre != vue.OpTexte || !o.Lignes {
						continue
					}
					h := p.police(clePour(o))
					old, _, _ := pSelectObject.Call(dc, h)
					texte := o.Texte
					largeur := p.d(o.R.X+o.R.W) - p.d(o.R.X)
					if vue.Coreen(texte) {
						texte = p.couper(dc, texte, largeur)
					}
					s, _ := windows.UTF16FromString(texte)
					rc := struct{ L, T, R, B int32 }{0, 0, int32(largeur), 0}
					pDrawText.Call(dc, uintptr(unsafe.Pointer(&s[0])), ^uintptr(0), uintptr(unsafe.Pointer(&rc)),
						dtWordBreak|dtNoPrefix|dtEditControl|0x400 /*DT_CALCRECT*/)
					pSelectObject.Call(dc, old)
					if dispo := p.d(o.R.Y+o.R.H) - p.d(o.R.Y); int(rc.B) > dispo {
						t.Errorf("%s %d ppp : %q demande %d px, case de %d px", l, dpi, o.Texte, rc.B, dispo)
					}
				}
			}
			p.liberer()
		}
	}
}

// Malgun Gothic seulement dans l'interface coréenne : en français et en anglais, un
// texte en hangul (case « 한국어 », dossier au nom coréen) garde la police par défaut.
func TestPoliceCoreenneSelonLaLangue(t *testing.T) {
	defer i18n.Set(i18n.FR)
	dossier := vue.Op{Genre: vue.OpTexte, Texte: `D:\게임\World of Warcraft`, Taille: 12}
	latin := vue.Op{Genre: vue.OpTexte, Texte: `D:\Games\World of Warcraft`, Taille: 12}
	glyphe := vue.Op{Genre: vue.OpGlyphe, Texte: vue.GlypheOK, Taille: 12}
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		attendu := l == i18n.KO
		if policeCoreenne(dossier) != attendu || policeCoreenne(vue.Op{Genre: vue.OpTexte, Texte: "한국어"}) != attendu {
			t.Errorf("%s : Malgun Gothic = %t attendu", l, attendu)
		}
		if policeCoreenne(latin) || policeCoreenne(glyphe) {
			t.Errorf("%s : texte latin ou glyphe en Malgun Gothic", l)
		}
	}
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	p := nouveauPeintre(96)
	defer p.liberer()
	for _, c := range []struct {
		l    i18n.Lang
		face string
	}{{i18n.FR, "Segoe UI"}, {i18n.EN, "Segoe UI"}, {i18n.KO, "Malgun Gothic"}} {
		i18n.Set(c.l)
		old, _, _ := pSelectObject.Call(dc, p.police(clePolice{taille: 12, coreen: policeCoreenne(dossier)}))
		var face [64]uint16
		pGetTextFace.Call(dc, uintptr(len(face)), uintptr(unsafe.Pointer(&face[0])))
		pSelectObject.Call(dc, old)
		if got := windowsString(face[:]); got != c.face {
			t.Errorf("%s : police %q au lieu de %q", c.l, got, c.face)
		}
	}
}

// couper ne coupe qu'aux espaces U+0020 : espaces insécables (U+00A0, U+202F) et
// blancs répétés restent tels quels.
func TestCouperGardeLesBlancs(t *testing.T) {
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	p := nouveauPeintre(96)
	defer p.liberer()
	old, _, _ := pSelectObject.Call(dc, p.police(clePolice{taille: 12, coreen: true}))
	defer pSelectObject.Call(dc, old)
	s := "“지금\u00a0전송”을 누르면\u202f바로  시작합니다.\n둘째 줄"
	if got := p.couper(dc, s, 10000); got != s {
		t.Errorf("ligne large modifiée : %q", got)
	}
	etroit := p.couper(dc, s, 1)
	if strings.ReplaceAll(etroit, "\n", " ") != strings.ReplaceAll(s, "\n", " ") {
		t.Errorf("seules des espaces U+0020 deviennent des retours : %q", etroit)
	}
	for _, ligne := range strings.Split(etroit, "\n") {
		if strings.HasPrefix(ligne, "지금") || strings.HasPrefix(ligne, "바로") {
			t.Errorf("coupure sur un espace insécable : %q", etroit)
		}
	}
}

// Dans chaque langue et à chaque échelle de Windows, chaque libellé d'une ligne tient
// dans sa case, mesuré avec la vraie police (rc.18 : neuf langues). Seuls les textes
// de données (message d'état, chemin, nom de périmètre, compte) peuvent finir en « … ».
func TestLibellesEntiersGDI(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer i18n.Set(i18n.FR)
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	var neuf []vue.Portee
	for i := 0; i < 9; i++ {
		neuf = append(neuf, vue.Portee{Nom: fmt.Sprintf("EU-%d", i), Total: 123456, Depuis: "18/09/2026"})
	}
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		date := time.Date(2026, 9, 18, 15, 4, 0, 0, time.UTC).Format(i18n.T("fmt.date"))
		for i := range neuf {
			neuf[i].Depuis = date
		}
		modeles := []vue.Modele{
			{Pret: false},
			{Pret: true, Code: "allsent", Message: "m", Envoyes: 123456, Attente: 12345, Refuses: 1234, Portees: neuf, Dossier: "D:/WoW", DossierEtat: vue.DossierPret},
			{Pret: true, Code: "notoken", Message: "m", Portees: neuf, PorteesOuvertes: true, PorteesMax: 6, PorteesDebut: 2, DossierEtat: vue.DossierAbsent},
			{Pret: true, Code: "pending", Message: "m", Portees: neuf[:2], DossierEtat: vue.DossierSansLua, Auctions: true, AuctionSent: 5000, AuctionPending: 2994, AuctionUnproven: 31},
		}
		donnees := map[string]bool{"m": true, "D:/WoW": true, "—": true, "Forever Pulse Companion": true}
		for _, p := range neuf {
			donnees[p.Nom] = true
		}
		for _, dpi := range []int{96, 120, 144, 192} {
			p := nouveauPeintre(dpi)
			for _, m := range modeles {
				ops, _, _, _ := vue.Construire(m, vue.Interaction{Survol: -1, Appui: -1, Focus: -1}, vue.Clair())
				for _, o := range ops {
					if o.Genre != vue.OpTexte || o.Lignes || donnees[o.Texte] || strings.HasPrefix(o.Texte, "v0") {
						continue
					}
					old, _, _ := pSelectObject.Call(dc, p.police(clePour(o)))
					s, _ := windows.UTF16FromString(o.Texte)
					var taille struct{ CX, CY int32 }
					pGetTextExtent.Call(dc, uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)-1), uintptr(unsafe.Pointer(&taille)))
					pSelectObject.Call(dc, old)
					if dispo := p.d(o.R.X+o.R.W) - p.d(o.R.X); int(taille.CX) > dispo {
						t.Errorf("%s %d ppp : %q demande %d px, case de %d px", l, dpi, o.Texte, taille.CX, dispo)
					}
				}
			}
			p.liberer()
		}
	}
}

// Microsoft YaHei UI seulement pour les idéogrammes de l'interface chinoise ; elle
// est bien installée et c'est elle que GDI choisit.
func TestPoliceChinoise(t *testing.T) {
	defer i18n.Set(i18n.FR)
	zh := vue.Op{Genre: vue.OpTexte, Texte: "简体中文", Taille: 12}
	for _, l := range i18n.Toutes {
		i18n.Set(l)
		if policeChinoise(zh) != (l == i18n.ZH) || policeChinoise(vue.Op{Genre: vue.OpTexte, Texte: "Send"}) {
			t.Errorf("%s : choix de police chinoise", l)
		}
	}
	dc, _, _ := pCreateCompatDCTst.Call(0)
	if dc == 0 {
		t.Skip("pas de contexte GDI")
	}
	defer pDeleteDC.Call(dc)
	p := nouveauPeintre(96)
	defer p.liberer()
	i18n.Set(i18n.ZH)
	old, _, _ := pSelectObject.Call(dc, p.police(clePour(zh)))
	var face [64]uint16
	pGetTextFace.Call(dc, uintptr(len(face)), uintptr(unsafe.Pointer(&face[0])))
	s, _ := windows.UTF16FromString(zh.Texte)
	idx := make([]uint16, len(s))
	pGetGlyphIndices.Call(dc, uintptr(unsafe.Pointer(&s[0])), uintptr(len(s)-1), uintptr(unsafe.Pointer(&idx[0])), 1 /*GGI_MARK_NONEXISTING_GLYPHS*/)
	pSelectObject.Call(dc, old)
	if got := windowsString(face[:]); got != "Microsoft YaHei UI" {
		t.Fatalf("police %q", got)
	}
	for i, g := range idx[:len(s)-1] {
		if g == 0xFFFF {
			t.Errorf("idéogramme %d sans glyphe", i)
		}
	}
}

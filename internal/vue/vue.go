package vue

import (
	"strconv"
	"strings"
	"unicode"

	"wowsync/internal/i18n"
)

// Largeur de la fenêtre (zone cliente), en pixels logiques (96 ppp).
const Largeur = 440

// Identifiants des zones cliquables. Les commandes gardent les valeurs de la 0.5.0.
const (
	Envoyer = 201 + iota
	_       // ancien « Coller le jeton » (retiré en 0.10.0) ; gardé pour la numérotation
	Journal
	Page
	Demarrage
	Effacer
	Desinstaller
	Reduire
	Quitter
	Langue   // bouton du sélecteur de langue (liste déroulante, rc.18)
	LangueFR // anciennes cases du sélecteur ; gardées pour la numérotation
	LangueEN
	Autres  // ligne « + N autres périmètres · Tout afficher » : déroule ou replie la liste
	Details // 0.7.0 : ligne « Dernier envoi » : détail de l'état (infobulle seule)
	PrixDetails
	Installations // 0.10.0 : « Gérer les installations » (page du compte)
	Dossier       // rc.11 : « Changer… », dossier du jeu
	LangueKO      // ancienne case « 한국어 » ; gardée pour la numérotation
	ListePortees  // rc.18 : liste dépliée des périmètres (molette seule, infobulle seule)
)

// État du dossier du jeu (mêmes valeurs que watch.EtatDossier).
const (
	DossierAbsent = iota
	DossierSansLua
	DossierPret
)

// Genre d'opération de dessin.
type Genre int

const (
	OpRect    Genre = iota // rectangle arrondi plein, bordure optionnelle
	OpDegrade              // dégradé vertical Couleur → Couleur2
	OpRond                 // disque
	OpTexte                // texte (une ligne avec « … », ou plusieurs lignes)
	OpGlyphe               // pictogramme de la police Segoe MDL2 Assets
	OpLogo                 // le symbole Forever Pulse (infini et pouls)
)

type Aligne int

const (
	Gauche Aligne = iota
	Centre
	Droite
)

type Rect struct{ X, Y, W, H int }

func (r Rect) Contient(x, y int) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }

// Agrandi : r élargi de d pixels de chaque côté.
func (r Rect) Agrandi(d int) Rect { return Rect{r.X - d, r.Y - d, r.W + 2*d, r.H + 2*d} }

type Op struct {
	Genre    Genre
	R        Rect
	Rayon    int
	Couleur  Couleur // remplissage, texte ou glyphe
	Couleur2 Couleur // bas du dégradé
	Bord     Couleur // OpRect : couleur de bordure si Epais > 0
	Epais    int     // OpRect : épaisseur de bordure ; OpRect sans remplissage si Vide
	Vide     bool    // OpRect : bordure seule
	Texte    string  // OpTexte ; OpGlyphe : un caractère
	Taille   int     // taille du texte en pixels logiques
	Gras     bool
	Aligne   Aligne
	Lignes   bool // plusieurs lignes (retour à la ligne automatique)
	Souligne bool
}

// Zone : une surface cliquable, dans l'ordre de passage de la touche Tab.
type Zone struct {
	ID      int
	R       Rect
	Bulle   string // infobulle
	Inactif bool
	Info    bool // infobulle seule : ni clic ni focus
}

// Portee : une ligne du cumul.
type Portee struct {
	Nom    string
	Total  int
	Depuis string
}

// Modele : ce que montre la fenêtre.
type Modele struct {
	Pret         bool // faux tant que le moteur n'a pas donné son premier état
	Couleur      int  // 0 vert, 1 orange, 2 rouge
	Code         string
	Message      string
	Connection   string
	Envoyes      int
	Attente      int
	Refuses      int
	DernierEnvoi string
	Portees      []Portee
	Demarrage    bool
	Version      string
	// 0.7.0 : fichier suivi, dernière lecture, derniers envois confirmés, données
	// en attente (lots et statistiques), dernière erreur. Une ligne par information.
	Details                                      []string
	AuctionSent, AuctionPending, AuctionUnproven int
	Auctions                                     bool

	// Code de comparaison d'une association en cours, affiché en grand à côté
	// de Connection : le même que celui de la page du site.
	ConnectionCode string

	// rc.11 : dossier du jeu surveillé et ce qu'on y trouve (DossierAbsent…).
	Dossier     string
	DossierEtat int

	// rc.18 : liste des périmètres dépliée (« Tout afficher »), première ligne
	// montrée quand elle défile, et nombre de lignes que l'écran peut montrer
	// (0 : pas de limite). État de la fenêtre, gardé par SetEtat.
	PorteesOuvertes bool
	PorteesDebut    int
	PorteesMax      int
}

// Connexion : la ligne d'association de la fenêtre et son code de comparaison.
// codeEtat est le Code de l'état du moteur. Un jeton absent ou refusé (« token »)
// ne masque jamais une association en cours : sur une installation neuve, le
// premier envoi sans jeton pose ce blocage, et le code doit pourtant rester lisible.
func Connexion(codeEtat, state, detail string) (texte, code string) {
	if codeEtat == "token" && (state == "" || state == "connected") {
		state, detail = "revoked", ""
	}
	switch state {
	case "":
		return "", ""
	case "pending":
		if detail != "" {
			return i18n.T("connect.compare"), detail
		}
	}
	return i18n.T("connect."+state, detail), ""
}

// Interaction : survol, appui, focus clavier, commandes en cours.
type Interaction struct {
	Survol, Appui, Focus int
	FocusVisible         bool
	Occupe               map[int]bool
}

// JetonManquant : l'action utile est de coller un jeton, pas d'envoyer.
func (m Modele) JetonManquant() bool { return m.Code == "notoken" || m.Code == "token" }

// MaxPortees : lignes du cumul affichées liste repliée ; au-delà, une ligne
// « + N autres · Tout afficher ».
const MaxPortees = 4

// MinPorteesOuvertes : lignes montrées au moins quand la liste est dépliée, même
// sur un petit écran (le reste défile à la molette).
const MinPorteesOuvertes = 6

// Depliable : la liste a plus de lignes que la carte repliée n'en montre.
func (m Modele) Depliable() bool { return len(m.Portees) > MaxPortees }

// fenetrePortees : périmètres montrés (début, nombre) et ligne de bas de liste.
// Repliée : les MaxPortees-1 premiers et la ligne « + N autres ». Dépliée : tous,
// ou PorteesMax s'ils ne tiennent pas à l'écran (la liste défile), et la ligne
// « Afficher moins ».
func (m Modele) fenetrePortees() (debut, n int, basDeListe bool) {
	total := len(m.Portees)
	if !m.Depliable() {
		return 0, total, false
	}
	if !m.PorteesOuvertes {
		return 0, MaxPortees - 1, true
	}
	n = total
	if m.PorteesMax > 0 {
		n = min(total, max(m.PorteesMax, MinPorteesOuvertes))
	}
	debut = min(max(m.PorteesDebut, 0), total-n)
	return debut, n, true
}

// DefilerPortees : nouvelle première ligne après pas lignes de défilement
// (négatif : vers le haut), bornée à la liste.
func (m Modele) DefilerPortees(pas int) int {
	debut, n, _ := m.fenetrePortees()
	return min(max(debut+pas, 0), max(len(m.Portees)-n, 0))
}

// LignesPossibles : nombre de lignes de périmètres que la liste dépliée peut montrer
// sans que la zone cliente dépasse hMax pixels logiques.
func LignesPossibles(m Modele, hMax int) int {
	m.PorteesOuvertes, m.PorteesMax = true, 0
	m.Portees = make([]Portee, MaxPortees+1)
	fixe := HauteurModele(m) - len(m.Portees)*28
	return max((hMax-fixe)/28, 1)
}

// Nombre : 51 767 (fr) ou 51,767 (en, ko) ; séparateur de la clé fmt.thousands.
func Nombre(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	sep := i18n.T("fmt.thousands")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// Hauteur de la zone cliente pour un nombre de périmètres donné (liste repliée).
func Hauteur(nPortees int) int {
	_, _, h := mesures(lignesCumul(Modele{Portees: make([]Portee, nPortees)}))
	return h
}

func HauteurModele(m Modele) int {
	_, _, h := mesures(lignesCumul(m))
	if m.Connection != "" {
		h += 42
	}
	return h
}

// lignesCumul : lignes de la carte du cumul (périmètres montrés et bas de liste).
func lignesCumul(m Modele) int {
	_, n, bas := m.fenetrePortees()
	if bas {
		n++
	}
	return max(n, 1)
}

// mesures : haut de la carte du cumul, sa hauteur, hauteur totale.
func mesures(lignes int) (yCumul, hCumul, total int) {
	yCumul = 330
	hCumul = 38 + lignes*28 + 8
	y := yCumul + hCumul + 14 // boutons
	y += 40 + 8 + 34 + 14     // deux rangées de boutons
	y += hDossier + 14        // dossier du jeu
	y += 52 + 14              // réglages
	return yCumul, hCumul, y + 50
}

// hDossier : hauteur de la carte « Dossier du jeu ».
const hDossier = 58

// Glyphes (Segoe MDL2 Assets, présente depuis Windows 10).
const (
	GlypheEnvoyer = ""
	GlypheLien    = ""
	GlypheJournal = ""
	GlypheHorloge = ""
	GlypheGlobe   = ""
	GlypheOK      = ""
	GlypheAttente = ""
	GlypheAlerte  = ""
	GlypheDossier = "" // dossier ouvert
	GlypheBas     = "" // chevron vers le bas
	GlypheHaut    = "" // chevron vers le haut
)

// Construire : les opérations de dessin et les zones cliquables, en pixels logiques.
func Construire(m Modele, in Interaction, th Theme) (ops []Op, zones []Zone, largeur, hauteur int) {
	W := Largeur
	yCumul, hCumul, H := mesures(lignesCumul(m))
	if m.Connection != "" {
		yCumul += 42
		H += 42
	}
	add := func(o Op) { ops = append(ops, o) }
	rect := func(r Rect, rayon int, fond Couleur) { add(Op{Genre: OpRect, R: r, Rayon: rayon, Couleur: fond}) }
	carte := func(r Rect) {
		add(Op{Genre: OpRect, R: r, Rayon: 10, Couleur: th.Carte, Bord: th.Bord, Epais: 1})
	}
	texte := func(r Rect, s string, taille int, gras bool, c Couleur, a Aligne) {
		add(Op{Genre: OpTexte, R: r, Texte: s, Taille: taille, Gras: gras, Couleur: c, Aligne: a})
	}
	glyphe := func(r Rect, g string, taille int, c Couleur) {
		add(Op{Genre: OpGlyphe, R: r, Texte: g, Taille: taille, Couleur: c, Aligne: Centre})
	}
	etat := func(id int) (survol, appui, occupe bool) {
		return in.Survol == id, in.Appui == id && in.Survol == id, in.Occupe[id]
	}

	// Fond
	rect(Rect{0, 0, W, H}, 0, th.Fond)

	// En-tête : dégradé de la marque, logo, nom, sous-titre, version.
	add(Op{Genre: OpDegrade, R: Rect{0, 0, W, 80}, Couleur: th.EnteteHaut, Couleur2: th.EnteteBas})
	// Symbole du logo Forever Pulse (rapport ≈ 1,68), fond transparent.
	add(Op{Genre: OpLogo, R: Rect{12, 17, 76, 45}})
	titleSize, titleWidth := 20, 248
	if len(m.Version) > 6 {
		titleSize, titleWidth = 18, W-96-40-7*(len(m.Version)+1)
	}
	texte(Rect{96, 16, titleWidth, 28}, "Forever Pulse Companion", titleSize, true, th.EnteteTexte, Gauche)
	texte(Rect{96, 44, W - 96 - 16, 18}, i18n.T("win.subtitle"), 12, false, th.EnteteDoux, Gauche)
	if m.Version != "" {
		v := "v" + m.Version
		pw := 16 + 7*len(v)
		rect(Rect{W - 16 - pw, 20, pw, 20}, 10, Melange(th.EnteteHaut, 0xFFFFFF, 0.14))
		texte(Rect{W - 16 - pw, 20, pw, 20}, v, 11, false, th.EnteteDoux, Centre)
	}

	// Carte d'état : pastille, message, conseil.
	code, msg, coul := m.Code, m.Message, m.Couleur
	if !m.Pret {
		code, msg, coul = "starting", i18n.T("win.starting"), 1
	}
	ce := th.Etat(coul)
	carte(Rect{16, 96, W - 32, 74})
	add(Op{Genre: OpRond, R: Rect{30, 113, 40, 40}, Couleur: Melange(th.Carte, ce, 0.16)})
	g := GlypheOK
	switch {
	case !m.Pret || coul == 1:
		g = GlypheAttente
	case coul == 2:
		g = GlypheAlerte
	}
	glyphe(Rect{30, 113, 40, 40}, g, 18, ce)
	texte(Rect{84, 106, W - 84 - 28, 24}, msg, 15, true, th.Texte, Gauche)
	// 36 px : la seconde ligne reste dessinée à 175 % (34 px la masquaient).
	add(Op{Genre: OpTexte, R: Rect{84, 130, W - 84 - 28, 36}, Texte: i18n.T("hint." + code), Taille: 12,
		Couleur: th.Doux, Lignes: true})

	// Trois compteurs.
	tuiles := []struct {
		n    int
		cle  string
		coul Couleur
	}{
		{m.Envoyes, "tile.sent", th.Texte},
		{m.Attente, "tile.pending", th.Alerte},
		{m.Refuses, "tile.rejected", th.Danger},
	}
	for i, t := range tuiles {
		r := Rect{16 + i*(128+12), 182, 128, 66}
		carte(r)
		c := t.coul
		if t.n == 0 {
			c = th.Texte
		}
		if !m.Pret {
			texte(Rect{r.X + 14, r.Y + 9, r.W - 28, 30}, "–", 24, true, th.Pale, Gauche)
		} else {
			texte(Rect{r.X + 14, r.Y + 9, r.W - 28, 30}, Nombre(t.n), 24, true, c, Gauche)
		}
		texte(Rect{r.X + 14, r.Y + 40, r.W - 28, 16}, i18n.T(t.cle), 12, false, th.Doux, Gauche)
	}

	// Dernier envoi.
	envoi := m.DernierEnvoi
	if envoi == "" {
		envoi = i18n.T("state.nosend")
	}
	glyphe(Rect{16, 257, 18, 20}, GlypheHorloge, 12, th.Pale)
	texte(Rect{38, 257, W - 38 - 16, 20}, envoi, 12, false, th.Doux, Gauche)
	if len(m.Details) > 0 {
		zones = append(zones, Zone{ID: Details, R: Rect{16, 257, W - 32, 20}, Bulle: strings.Join(m.Details, "\n"), Info: true})
	}

	// Cumul par périmètre.
	if m.Auctions {
		texte(Rect{16, 282, W - 32, 20}, i18n.T("win.auctions", m.AuctionSent, m.AuctionPending), 12, false, th.Doux, Gauche)
		texte(Rect{16, 302, W - 32, 20}, i18n.T("win.auctiondays", m.AuctionUnproven), 12, false, th.Doux, Gauche)
		zones = append(zones, Zone{ID: PrixDetails, R: Rect{16, 282, W - 32, 40}, Bulle: strings.Join(m.Details, "\n"), Info: true})
	}
	carte(Rect{16, yCumul, W - 32, hCumul})
	texte(Rect{32, yCumul + 12, W - 64, 18}, i18n.T("win.cumul"), 12, true, th.Doux, Gauche)
	y := yCumul + 38
	if len(m.Portees) == 0 {
		texte(Rect{32, y, W - 64, 28}, i18n.T("state.nocumul"), 13, false, th.Pale, Gauche)
	}
	debut, n, basDeListe := m.fenetrePortees()
	defile := m.PorteesOuvertes && n < len(m.Portees)
	largeurLigne := W - 64
	if defile {
		largeurLigne -= 10 // place de la barre de défilement
	}
	for i, p := range m.Portees[debut : debut+n] {
		if i > 0 {
			rect(Rect{32, y, largeurLigne, 1}, 0, th.Separateur)
		}
		texte(Rect{32, y, 176, 28}, p.Nom, 13, false, th.Texte, Gauche)
		texte(Rect{208, y, 118, 28}, i18n.T("win.since", p.Depuis), 12, false, th.Pale, Droite)
		texte(Rect{330, y, 32 + largeurLigne - 330, 28}, Nombre(p.Total), 15, true, th.Texte, Droite)
		y += 28
	}
	if defile {
		// Barre de défilement : la piste couvre la liste, le curseur sa part visible.
		haut := yCumul + 38
		piste := Rect{W - 32 - 6, haut + 2, 4, n*28 - 4}
		rect(piste, 2, th.Piste)
		hc := max(piste.H*n/len(m.Portees), 16)
		yc := piste.Y + (piste.H-hc)*debut/(len(m.Portees)-n)
		rect(Rect{piste.X, yc, piste.W, hc}, 2, th.Pale)
		zones = append(zones, Zone{ID: ListePortees, R: Rect{32, haut, W - 64, n * 28},
			Bulle: lignesBulle(m.Portees[debut : debut+n]), Info: true})
	}
	if basDeListe {
		// Bas de liste cliquable : « + N autres · Tout afficher ▾ » ou « Afficher moins ▴ ».
		rect(Rect{32, y, W - 64, 1}, 0, th.Separateur)
		r := Rect{32, y + 1, W - 64, 27}
		survol, appui, _ := etat(Autres)
		if survol || appui {
			rect(r, 6, th.BoutonSurvol)
		}
		action, g := i18n.T("win.showall"), GlypheBas
		if m.PorteesOuvertes {
			action, g = i18n.T("win.showless"), GlypheHaut
			if defile {
				texte(Rect{40, y, 196, 28}, strconv.Itoa(debut+1)+"–"+strconv.Itoa(debut+n)+" / "+strconv.Itoa(len(m.Portees)), 12, false, th.Pale, Gauche)
			}
		} else {
			texte(Rect{40, y, 196, 28}, i18n.T("win.more", len(m.Portees)-n), 12, false, th.Pale, Gauche)
		}
		// Action alignée à droite, contre le chevron, dans une case large (les
		// libellés traduits sont plus longs que l'estimation ne le dit parfois).
		add(Op{Genre: OpTexte, R: Rect{W - 32 - 8 - 16 - 140, y, 140, 28}, Texte: action, Taille: 12, Gras: true,
			Couleur: th.Accent, Souligne: survol, Aligne: Droite})
		glyphe(Rect{W - 32 - 8 - 14, y, 14, 28}, g, 10, th.Accent)
		bulle := i18n.T("tip.scopes")
		if !m.PorteesOuvertes {
			bulle += "\n\n" + lignesBulle(m.Portees[n:])
		}
		zones = append(zones, Zone{ID: Autres, R: r, Bulle: bulle})
	}

	// Actions : l'action utile en premier, en couleur.
	if m.Connection != "" {
		largeurTexte := W - 48
		if m.ConnectionCode != "" {
			// Le code, en grand et à droite : c'est lui que l'on compare avec la page.
			largeurTexte = W - 48 - 160
			add(Op{Genre: OpRect, R: Rect{W - 24 - 150, yCumul - 42, 150, 34}, Rayon: 8, Couleur: th.Carte, Bord: th.Accent, Epais: 1})
			texte(Rect{W - 24 - 150, yCumul - 42, 150, 34}, m.ConnectionCode, 20, true, th.Accent, Centre)
		}
		add(Op{Genre: OpTexte, R: Rect{24, yCumul - 42, largeurTexte, 36}, Texte: m.Connection, Taille: 12, Couleur: th.Texte, Lignes: true})
		bulle := m.Connection
		if m.ConnectionCode != "" {
			bulle = i18n.T("connect.pending", m.ConnectionCode)
		}
		zones = append(zones, Zone{ID: 990, R: Rect{24, yCumul - 42, W - 48, 36}, Bulle: bulle, Info: true})
	}
	yb := yCumul + hCumul + 14
	premier, second := Envoyer, Page
	if m.JetonManquant() {
		premier, second = Page, Envoyer
	}
	bouton := func(id int, r Rect, primaire bool, g, cle, bulle string) {
		survol, appui, occupe := etat(id)
		fond, bord, coulTexte := th.Bouton, th.Bord, th.Texte
		if primaire {
			fond, bord, coulTexte = th.Accent, th.Accent, th.SurAccent
			if appui {
				fond = th.AccentAppui
			} else if survol {
				fond = th.AccentSurvol
			}
		} else if appui {
			fond = th.BoutonAppui
		} else if survol {
			fond = th.BoutonSurvol
		}
		label := i18n.T(cle)
		if occupe {
			label = i18n.T("btn.busy")
			if id == Envoyer {
				label = i18n.T("btn.sending")
			}
			if primaire {
				fond = Melange(th.Accent, th.Fond, 0.35)
			} else {
				coulTexte = th.Pale
			}
		}
		add(Op{Genre: OpRect, R: r, Rayon: 8, Couleur: fond, Bord: bord, Epais: 1})
		if g != "" {
			gc := coulTexte
			if !primaire && !occupe {
				gc = th.Accent
			}
			glyphe(Rect{r.X + 12, r.Y, 20, r.H}, g, 14, gc)
			texte(Rect{r.X + 34, r.Y, r.W - 34 - 10, r.H}, label, 13, primaire, coulTexte, Centre)
		} else {
			texte(r, label, 13, primaire, coulTexte, Centre)
		}
		zones = append(zones, Zone{ID: id, R: r, Bulle: i18n.T(bulle), Inactif: occupe})
	}
	gl := map[int]string{Envoyer: GlypheEnvoyer, Page: ""}
	cles := map[int]string{Envoyer: "btn.send", Page: "btn.connect"}
	bulles := map[int]string{Envoyer: "tip.send", Page: "tip.connect"}
	bw := (W - 32 - 8) / 2
	bouton(premier, Rect{16, yb, bw, 40}, true, gl[premier], cles[premier], bulles[premier])
	bouton(second, Rect{16 + bw + 8, yb, bw, 40}, false, gl[second], cles[second], bulles[second])
	yb += 48
	bouton(Installations, Rect{16, yb, bw, 34}, false, GlypheLien, "btn.installations", "tip.installations")
	bouton(Journal, Rect{16 + bw + 8, yb, bw, 34}, false, GlypheJournal, "btn.log", "tip.log")
	yb += 34 + 14

	// Dossier du jeu : chemin surveillé, ce qu'on y trouve, bouton « Changer… ».
	carte(Rect{16, yb, W - 32, hDossier})
	{
		bx := W - 16 - 12 - 96
		etatTexte, etatCoul := i18n.T("dir.ready"), th.Doux
		switch m.DossierEtat {
		case DossierAbsent:
			etatTexte, etatCoul = i18n.T("dir.absent"), th.Danger
		case DossierSansLua:
			etatTexte, etatCoul = i18n.T("dir.nolua"), th.Alerte
		}
		glyphe(Rect{28, yb, 20, hDossier}, GlypheDossier, 14, th.Accent)
		texte(Rect{56, yb + 8, bx - 56 - 8, 18}, i18n.T("dir.title")+" · "+etatTexte, 12, true, etatCoul, Gauche)
		chemin := m.Dossier
		if chemin == "" {
			chemin = "—"
		}
		texte(Rect{56, yb + 28, bx - 56 - 8, 20}, chemin, 12, false, th.Texte, Gauche)
		zones = append(zones, Zone{ID: 991, R: Rect{24, yb + 4, bx - 24 - 8, hDossier - 8},
			Bulle: m.Dossier + "\n" + i18n.T("tip.dirpath"), Info: true})
		bouton(Dossier, Rect{bx, yb + 12, 96, 34}, m.DossierEtat == DossierAbsent, "", "btn.dir", "tip.dir")
	}
	yb += hDossier + 14

	// Réglages : interrupteur « Lancer au démarrage » et langue.
	carte(Rect{16, yb, W - 32, 52})
	{
		survol, _, _ := etat(Demarrage)
		piste := th.Piste
		if m.Demarrage {
			piste = th.Accent
			if survol {
				piste = th.AccentSurvol
			}
		} else if survol {
			piste = Melange(th.Piste, th.Texte, 0.12)
		}
		rect(Rect{30, yb + 16, 40, 20}, 10, piste)
		kx := 33
		if m.Demarrage {
			kx = 53
		}
		add(Op{Genre: OpRond, R: Rect{kx, yb + 19, 14, 14}, Couleur: 0xFFFFFF})
		// Le sélecteur de langue laisse moins de place : au besoin, le libellé passe
		// sur deux lignes, centrées dans la carte.
		tw := xLangues - 8 - 80
		if s := i18n.T("win.autostart"); LargeurTexte(s, 13) <= tw {
			texte(Rect{80, yb, tw, 52}, s, 13, false, th.Texte, Gauche)
		} else {
			// 40 px : deux lignes entières à toutes les échelles (36 px masquaient la seconde à 150 %).
			add(Op{Genre: OpTexte, R: Rect{80, yb + 8, tw, 40}, Texte: s, Taille: 13, Couleur: th.Texte, Lignes: true})
		}
		zones = append(zones, Zone{ID: Demarrage, R: Rect{24, yb + 8, xLangues - 8 - 24, 36}, Bulle: i18n.T("tip.autostart")})
	}
	{
		// Sélecteur de langue (rc.18) : un bouton « globe · langue · chevron » qui ouvre
		// la liste de toutes les langues, chacune écrite dans sa propre langue.
		r := Rect{xLangues, yb + 10, largeurLangues, 32}
		survol, appui, _ := etat(Langue)
		fond := th.Bouton
		if appui {
			fond = th.BoutonAppui
		} else if survol {
			fond = th.BoutonSurvol
		}
		add(Op{Genre: OpRect, R: r, Rayon: 8, Couleur: fond, Bord: th.Bord, Epais: 1})
		glyphe(Rect{r.X + 10, r.Y, 18, r.H}, GlypheGlobe, 14, th.Accent)
		texte(Rect{r.X + 34, r.Y, r.W - 34 - 30, r.H}, i18n.Nom(i18n.Get()), 12, false, th.Texte, Gauche)
		glyphe(Rect{r.X + r.W - 10 - 12, r.Y, 12, r.H}, GlypheBas, 10, th.Doux)
		zones = append(zones, Zone{ID: Langue, R: r, Bulle: BulleLangue()})
	}
	yb += 52 + 14

	// Pied : actions rares à gauche (liens), Réduire / Quitter à droite.
	rect(Rect{0, yb, W, H - yb}, 0, th.Pied)
	rect(Rect{0, yb, W, 1}, 0, th.Bord)
	lien := func(id int, x, w int, cle, bulle string) {
		survol, _, occupe := etat(id)
		c := th.Doux
		if survol && !occupe {
			c = th.Danger
		}
		r := Rect{x, yb + 10, w, 30}
		add(Op{Genre: OpTexte, R: r, Texte: i18n.T(cle), Taille: 12, Couleur: c, Souligne: survol && !occupe})
		zones = append(zones, Zone{ID: id, R: r, Bulle: i18n.T(bulle), Inactif: occupe})
	}
	lw := largeurLien(i18n.T("lnk.wipe"))
	lien(Effacer, 16, lw, "lnk.wipe", "tip.wipe")
	lien(Desinstaller, 16+lw+12, largeurLien(i18n.T("lnk.uninstall")), "lnk.uninstall", "tip.uninstall")
	bouton(Reduire, Rect{W - 16 - 80 - 6 - 80, yb + 10, 80, 30}, false, "", "btn.minimize", "tip.minimize")
	bouton(Quitter, Rect{W - 16 - 80, yb + 10, 80, 30}, false, "", "btn.quit", "tip.quit")

	// Focus clavier : anneau autour de la zone.
	if in.FocusVisible {
		for _, z := range zones {
			if z.ID == in.Focus && !z.Info {
				add(Op{Genre: OpRect, R: z.R.Agrandi(3), Rayon: 10, Vide: true, Bord: th.Accent, Epais: 2})
			}
		}
	}
	return ops, zones, W, H
}

// BulleLangue : l'infobulle du sélecteur. Hors de l'anglais, elle finit par
// « (Language) » : qui ne lit pas la langue affichée retrouve le sélecteur.
func BulleLangue() string {
	b := i18n.Nom(i18n.Get()) + " · " + i18n.T("tip.lang")
	if i18n.Get() != i18n.EN {
		b += "\n(Language)"
	}
	return b
}

// lignesBulle : une ligne d'infobulle par périmètre (nom complet, total, date).
func lignesBulle(ps []Portee) string {
	var l []string
	for _, p := range ps {
		l = append(l, p.Nom+" : "+Nombre(p.Total)+" ("+i18n.T("win.since", p.Depuis)+")")
	}
	return strings.Join(l, "\n")
}

// largeurLangues : le bouton du sélecteur de langue (globe, nom de la langue la plus
// large dans sa propre langue, chevron) : sa largeur ne change pas avec la langue.
var largeurLangues = func() int {
	w := 0
	for _, l := range i18n.Toutes {
		w = max(w, LargeurTexte(i18n.Nom(l), 12))
	}
	return 10 + 18 + 6 + w + 8 + 12 + 10
}()

// xLangues : bord gauche du sélecteur de langue.
var xLangues = Largeur - 16 - 14 - largeurLangues

// large : syllabe hangul, idéogramme ou kana, environ un cadratin de large.
func large(r rune) bool {
	return unicode.In(r, unicode.Hangul, unicode.Han, unicode.Hiragana, unicode.Katakana) || (r >= 0xFF01 && r <= 0xFF60)
}

// Coreen : le texte contient du hangul (le peintre choisit alors Malgun Gothic).
func Coreen(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Hangul, r) {
			return true
		}
	}
	return false
}

// Chinois : le texte contient des idéogrammes (le peintre choisit alors Microsoft
// YaHei UI dans l'interface chinoise).
func Chinois(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// Large : le texte contient un caractère d'environ un cadratin (hangul, idéogramme).
func Large(s string) bool {
	for _, r := range s {
		if large(r) {
			return true
		}
	}
	return false
}

// LargeurTexte : estimation large d'un texte de taille px (Segoe UI 12 px ≈ 6,3 px
// par caractère latin, estimé 6,5 ; Malgun Gothic 12 px : 12 px par syllabe hangul).
func LargeurTexte(s string, taille int) int {
	etroits, larges := 0, 0
	cjk := Large(s)
	for _, r := range s {
		// Points de suspension « …… » d'un texte chinois : pleine chasse en YaHei.
		if large(r) || cjk && r == '…' {
			larges++
		} else {
			etroits++
		}
	}
	return (etroits*13 + larges*24) * taille / 24
}

// largeurLien : largeur d'un lien du pied (12 px), marge comprise.
func largeurLien(s string) int { return LargeurTexte(s, 12) + 4 }

// Package i18n : textes de l'interface, une table par langue.
//
// Le journal technique et les sorties de la ligne de commande restent en français ;
// tout ce que la fenêtre, le menu et les notifications affichent passe par T.
//
// Ajouter une langue : un fichier textes_<code>.go (mêmes clés que textes_en.go,
// mêmes verbes de format pour chaque argument) et une ligne dans langues. Le
// sélecteur de la fenêtre et le menu de l'icône listent la table : rien d'autre à
// déclarer. Une clé absente d'une langue s'affiche en anglais.
package i18n

import (
	"fmt"
	"strings"
	"sync/atomic"
)

type Lang string

// Codes enregistrés dans config.toml : ceux du site (src/i18n/locales.ts).
const (
	FR Lang = "fr"
	EN Lang = "en"
	KO Lang = "ko"
	ES Lang = "es"
	PT Lang = "pt-BR"
	IT Lang = "it"
	DE Lang = "de"
	RU Lang = "ru"
	ZH Lang = "zh-CN"
)

// langue : une ligne de la table des langues.
type langue struct {
	code   Lang
	nom    string            // nom de la langue dans cette langue (liste de choix)
	court  string            // libellé du sélecteur de la fenêtre
	textes map[string]string // clé → texte ; clé absente = anglais
}

// langues : dans l'ordre de la liste de choix, celui du menu des langues du site
// (rc.18 : les neuf langues du site). L'anglais sert de repli.
var langues = []langue{
	{EN, "English", "EN", en},
	{FR, "Français", "FR", fr},
	{ES, "Español", "ES", es},
	{PT, "Português", "PT", ptBR},
	{IT, "Italiano", "IT", it},
	{DE, "Deutsch", "DE", de},
	{RU, "Русский", "RU", ru},
	{ZH, "简体中文", "中文", zhCN},
	{KO, "한국어", "한국어", ko},
}

// parCode : index de langues ; Toutes : les codes, dans l'ordre de la liste de choix.
var (
	parCode = map[Lang]*langue{}
	Toutes  []Lang
)

var cur atomic.Value

func init() {
	for i := range langues {
		parCode[langues[i].code] = &langues[i]
		Toutes = append(Toutes, langues[i].code)
	}
	cur.Store(FR)
}

// Parse : un code de la table (« fr », « en »…) ; toute autre valeur est refusée.
func Parse(s string) (Lang, bool) {
	if _, ok := parCode[Lang(s)]; ok {
		return Lang(s), true
	}
	return "", false
}

// Set choisit la langue ; une valeur inconnue est ignorée.
func Set(l Lang) {
	if _, ok := Parse(string(l)); ok {
		cur.Store(l)
	}
}

func Get() Lang { return cur.Load().(Lang) }

// Choisie : la langue du réglage si elle est valide ; sinon (rc.18) la première
// langue d'affichage de Windows que le Companion connaît (systeme, dans l'ordre de
// préférence de Windows), sinon l'anglais. Le journal et la ligne de commande
// restent en français.
func Choisie(reglage string, systeme ...string) Lang {
	if l, ok := Parse(reglage); ok {
		return l
	}
	for _, tag := range systeme {
		if l, ok := DepuisSysteme(tag); ok {
			return l
		}
	}
	return EN
}

// DepuisSysteme : la langue du Companion pour une étiquette de langue Windows
// (« de-DE », « pt-PT », « zh-Hans-CN »…). Toute variante d'une langue de la table
// donne cette langue : le portugais donne pt-BR et tout chinois zh-CN, seules
// variantes du site.
func DepuisSysteme(tag string) (Lang, bool) {
	base, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(strings.ReplaceAll(tag, "_", "-"))), "-")
	for _, l := range Toutes {
		if b, _, _ := strings.Cut(strings.ToLower(string(l)), "-"); b == base && base != "" {
			return l, true
		}
	}
	return "", false
}

// texte : le texte de la clé dans la langue l, sinon en anglais.
func texte(l Lang, key string) (string, bool) {
	if g, ok := parCode[l]; ok {
		if s, ok := g.textes[key]; ok && s != "" {
			return s, true
		}
	}
	s, ok := en[key]
	return s, ok
}

// T renvoie le texte de la clé dans la langue choisie (anglais si la clé y
// manque), formaté avec args. Une clé inconnue est renvoyée telle quelle.
func T(key string, args ...any) string {
	s, ok := texte(Get(), key)
	if !ok {
		return key
	}
	if len(args) == 0 {
		return s
	}
	return fmt.Sprintf(s, args...)
}

// Nom : le nom d'une langue dans cette langue (liste de choix) ; anglais si inconnue.
func Nom(l Lang) string {
	if g, ok := parCode[l]; ok {
		return g.nom
	}
	return parCode[EN].nom
}

// Court : le libellé de la langue dans le sélecteur de la fenêtre (« FR », « EN »…).
func Court(l Lang) string {
	if g, ok := parCode[l]; ok {
		return g.court
	}
	return parCode[EN].court
}

// LanguesEnvironnement : les langues d'un système POSIX dans l'ordre où gettext
// les lit (LANGUAGE, puis LC_ALL, LC_MESSAGES, LANG), sans jeu de caractères ni
// variante (« fr_FR.UTF-8@euro » → « fr_FR ») ; « C » et « POSIX » sont ignorés.
// Ce sont les étiquettes que Choisie passe à DepuisSysteme.
func LanguesEnvironnement(getenv func(string) string) []string {
	var out []string
	ajoute := func(v string) {
		v, _, _ = strings.Cut(v, ".")
		v, _, _ = strings.Cut(v, "@")
		v = strings.TrimSpace(v)
		if v == "" || v == "C" || v == "POSIX" {
			return
		}
		out = append(out, v)
	}
	for _, v := range strings.Split(getenv("LANGUAGE"), ":") {
		ajoute(v)
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		ajoute(getenv(k))
	}
	return out
}

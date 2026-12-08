//go:build linux && cgo

package webui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wowsync/internal/vue"
)

func TestLogoDataURI(t *testing.T) {
	u := logoDataURI()
	if !strings.HasPrefix(u, "data:image/png;base64,") {
		t.Fatalf("logo = %.40q", u)
	}
	if len(u) < 1000 {
		t.Fatalf("logo trop court : %d octets", len(u))
	}
}

func TestEditeurTerminal(t *testing.T) {
	dir := t.TempDir()
	terminal := filepath.Join(dir, "xdg-terminal-exec")
	if err := os.WriteFile(terminal, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	t.Setenv("VISUAL", "nvim -R")
	t.Setenv("EDITOR", "nano")
	got, args, ok := editeurTerminal("/tmp/companion.log")
	if !ok || got != terminal || strings.Join(args, " ") != "nvim -R /tmp/companion.log" {
		t.Fatalf("éditeur = %q %q %t", got, args, ok)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if _, _, ok := editeurTerminal("/tmp/companion.log"); ok {
		t.Fatal("aucun éditeur ne doit produire de commande")
	}
}

func TestDossiersBattleNetWine(t *testing.T) {
	prefix := t.TempDir()
	t.Setenv("WINEPREFIX", prefix)
	var trouve bool
	for _, d := range DossiersBattleNet() {
		if d == filepath.Join(prefix, "drive_c", "Program Files (x86)", "World of Warcraft") {
			trouve = true
		}
	}
	if !trouve {
		t.Fatal("préfixe Wine absent des candidats")
	}
}

func TestAutostart(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	// Un programme installé par le système : dossiers à root, non modifiables.
	sur, err := filepath.EvalSymlinks("/usr/bin/env")
	if err != nil {
		t.Skip("pas de /usr/bin/env")
	}
	defer func(f func() (string, error)) { executable = f }(executable)
	executable = func() (string, error) { return sur, nil }
	if StartsWithWindows() {
		t.Fatal("autostart présent avant activation")
	}
	if err := StartWithWindows(true); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(cfg, "autostart", "forever-pulse-companion.desktop")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "Exec=\""+sur+"\" --tray\n") {
		t.Fatalf("autostart sans --tray :\n%s", b)
	}
	if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("droits de l'entrée : %v %v", fi.Mode(), err)
	}
	if !StartsWithWindows() {
		t.Fatal("autostart non détecté")
	}
	if err := StartWithWindows(false); err != nil {
		t.Fatal(err)
	}
	if StartsWithWindows() {
		t.Fatal("autostart encore présent")
	}
}

// Un programme lancé depuis un dossier temporaire ou partagé n'est jamais inscrit
// au lancement de session : un autre compte pourrait le remplacer.
func TestAutostartRefuseDossierTemporaire(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	exe := filepath.Join(t.TempDir(), "forever-pulse-companion")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	defer func(f func() (string, error)) { executable = f }(executable)
	executable = func() (string, error) { return exe, nil }
	if err := StartWithWindows(true); err == nil {
		t.Fatal("programme temporaire inscrit au démarrage")
	}
	if StartsWithWindows() {
		t.Fatal("entrée d'autostart créée malgré le refus")
	}
}

func TestAutostartXDGRelatif(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "relatif/config")
	if _, err := autostartPath(); err == nil {
		t.Fatal("XDG_CONFIG_HOME relatif accepté")
	}
}

func TestCheminSur(t *testing.T) {
	uid, gid := os.Getuid(), os.Getgid()
	if sur, err := filepath.EvalSymlinks("/usr/bin/env"); err == nil {
		if err := cheminSur(sur, uid, gid, dossiersTemporaires()); err != nil {
			t.Fatalf("%s refusé : %v", sur, err)
		}
	}
	for _, p := range []string{"relatif/prog", "/usr/bin/../bin/env", "/usr/bin/a\nb"} {
		if err := cheminSur(p, uid, gid, nil); !errors.Is(err, errDossierNonSur) {
			t.Errorf("%q : %v", p, err)
		}
	}
	base := t.TempDir()
	dir := filepath.Join(base, "partage")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "prog")
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := cheminSur(exe, uid, gid, []string{base}); !errors.Is(err, errDossierNonSur) {
		t.Fatalf("dossier temporaire accepté : %v", err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	err := cheminSur(exe, uid, gid, nil)
	if !errors.Is(err, errDossierNonSur) || !strings.Contains(err.Error(), dir) {
		t.Fatalf("dossier modifiable par tous accepté : %v", err)
	}
	if err := os.Chmod(dir, 0o770); err != nil {
		t.Fatal(err)
	}
	err = cheminSur(exe, uid, gid+1, nil)
	if !errors.Is(err, errDossierNonSur) || !strings.Contains(err.Error(), dir) {
		t.Fatalf("dossier modifiable par un autre groupe accepté : %v", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(exe, 0o757); err != nil {
		t.Fatal(err)
	}
	err = cheminSur(exe, uid, gid, nil)
	if !errors.Is(err, errDossierNonSur) || !strings.Contains(err.Error(), exe) {
		t.Fatalf("programme modifiable par tous accepté : %v", err)
	}
}

func TestArgumentExec(t *testing.T) {
	cas := map[string]string{
		"/home/a/bin/prog":   `"/home/a/bin/prog"`,
		"/home/a b/prog":     `"/home/a b/prog"`,
		"/home/a\"b/p$x%y`z": "\"/home/a\\\\\"b/p\\\\$x%%y\\\\`z\"",
		`/home/a\b`:          `"/home/a\\\\b"`,
	}
	for in, want := range cas {
		if got := argumentExec(in); got != want {
			t.Errorf("argumentExec(%q) = %s, attendu %s", in, got, want)
		}
	}
}

func TestSansBalises(t *testing.T) {
	if got := sansBalises(`<a href="x">1 & 2</a>`); got != `&lt;a href="x"&gt;1 &amp; 2&lt;/a&gt;` {
		t.Fatalf("sansBalises = %s", got)
	}
}

func TestThemeSombreGTK(t *testing.T) {
	t.Setenv("GTK_THEME", "Adwaita:dark")
	if !themeSombre() {
		t.Fatal("GTK_THEME sombre non détecté")
	}
	t.Setenv("GTK_THEME", "Adwaita:light")
	// gsettings peut encore annoncer un thème sombre sur la machine de test.
	_ = themeSombre()
}

func TestSetEtatPreservesStartAtLogin(t *testing.T) {
	w := NewWindow()
	w.SetChecked(true)
	w.SetEtat(vue.Modele{Version: "1", Message: "x"})
	w.mu.Lock()
	on := w.modele.Demarrage
	w.mu.Unlock()
	if !on {
		t.Fatal("SetEtat a effacé « lancer à la connexion »")
	}
}

// rc.18 : la liste dépliée des périmètres est un état de la fenêtre, gardé d'une
// mise à jour du moteur à l'autre ; le défilement reste borné à la liste.
func TestListePorteesGardeeEtBornee(t *testing.T) {
	w := NewWindow()
	ps := make([]vue.Portee, 12)
	w.SetEtat(vue.Modele{Portees: ps})
	w.publish() // sans fenêtre : calcule seulement les zones (dont « Autres »)
	w.activate(vue.Autres)
	w.mu.Lock()
	w.limiterListe(600) // petit écran : la liste dépliée défile
	max := w.modele.PorteesMax
	w.mu.Unlock()
	if max <= 0 {
		t.Fatalf("PorteesMax = %d", max)
	}
	w.defiler(100)
	w.SetEtat(vue.Modele{Portees: ps, Version: "2"})
	w.mu.Lock()
	m := w.modele
	w.mu.Unlock()
	if !m.PorteesOuvertes || m.PorteesMax != max {
		t.Fatalf("état de la liste perdu : %+v", m)
	}
	if want := m.DefilerPortees(0); m.PorteesDebut != want || m.PorteesDebut == 0 {
		t.Fatalf("PorteesDebut = %d, borne %d", m.PorteesDebut, want)
	}
	w.activate(vue.Autres)
	w.mu.Lock()
	ouvert, debut := w.modele.PorteesOuvertes, w.modele.PorteesDebut
	w.mu.Unlock()
	if ouvert || debut != 0 {
		t.Fatalf("repli : ouvert=%t debut=%d", ouvert, debut)
	}
}

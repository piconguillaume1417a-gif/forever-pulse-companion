//go:build linux && cgo

package webui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"wowsync/internal/i18n"
)

// errDossierNonSur : le programme est dans un dossier temporaire ou modifiable
// par un autre compte. L'inscrire au lancement de session donnerait à ce compte
// un moyen d'exécuter du code sous l'identité de l'utilisateur.
var errDossierNonSur = errors.New("dossier du programme non sûr")

// executable : os.Executable, remplacé dans les tests (le binaire de test est
// construit dans un dossier temporaire).
var executable = os.Executable

// autostartPath : $XDG_CONFIG_HOME/autostart/…, ou ~/.config/autostart/…. Un
// $XDG_CONFIG_HOME relatif est refusé (os.UserConfigDir).
func autostartPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(base) {
		return "", fmt.Errorf("dossier de configuration relatif : %s", base)
	}
	return filepath.Join(base, "autostart", "forever-pulse-companion.desktop"), nil
}

// StartWithWindows crée ou retire l'entrée XDG autostart. Le nom reprend celui
// de Windows pour garder une seule interface.
func StartWithWindows(on bool) error {
	p, err := autostartPath()
	if err != nil {
		return err
	}
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	exe, err := executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	if err := cheminSur(exe, os.Getuid(), os.Getgid(), dossiersTemporaires()); err != nil {
		if errors.Is(err, errDossierNonSur) {
			return errors.New(i18n.T("autostart.unsafe"))
		}
		return err
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return ecrireAtomique(p, []byte(entreeDesktop(exe)))
}

func StartsWithWindows() bool {
	p, err := autostartPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// entreeDesktop : le fichier .desktop d'autostart pour exe.
func entreeDesktop(exe string) string {
	return "[Desktop Entry]\nType=Application\nName=" + AppName +
		"\nComment=Forever Pulse Companion\nExec=" + argumentExec(exe) + " --tray\n" +
		"Terminal=false\nX-GNOME-Autostart-enabled=true\n"
}

// argumentExec met un chemin entre guillemets pour la clé Exec, selon la
// spécification Desktop Entry : dans les guillemets, « " », « ` », « $ » et
// « \ » sont précédés d'une barre oblique inverse ; puis la règle des chaînes
// double chaque barre oblique inverse ; enfin « % » devient « %% » (code de champ).
func argumentExec(p string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range p {
		switch r {
		case '"', '`', '$', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	s := strings.ReplaceAll(b.String(), `\`, `\\`)
	return strings.ReplaceAll(s, "%", "%%")
}

// dossiersTemporaires : dossiers où tout compte peut déposer un fichier.
func dossiersTemporaires() []string {
	var out []string
	for _, d := range []string{"/tmp", "/var/tmp", "/dev/shm", os.TempDir()} {
		if d == "" {
			continue
		}
		if r, err := filepath.EvalSymlinks(d); err == nil {
			d = r
		}
		out = append(out, filepath.Clean(d))
	}
	return out
}

// cheminSur vérifie qu'exe (chemin absolu, liens déjà résolus) est un fichier
// ordinaire, hors des dossiers temporaires, et que ni lui ni aucun dossier
// parent ne peut être modifié par un autre compte : propriétaire uid ou root,
// pas d'écriture pour les autres, ni pour le groupe sauf s'il s'agit du groupe
// principal de l'utilisateur (groupe privé des distributions à umask 002).
func cheminSur(exe string, uid, gid int, temporaires []string) error {
	if !filepath.IsAbs(exe) || filepath.Clean(exe) != exe {
		return fmt.Errorf("%w : chemin non absolu %q", errDossierNonSur, exe)
	}
	for _, r := range exe {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("%w : caractère de contrôle dans %q", errDossierNonSur, exe)
		}
	}
	for _, t := range temporaires {
		if exe == t || strings.HasPrefix(exe, strings.TrimSuffix(t, "/")+"/") {
			return fmt.Errorf("%w : %s est dans %s", errDossierNonSur, exe, t)
		}
	}
	for p := exe; ; p = filepath.Dir(p) {
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if p == exe && !fi.Mode().IsRegular() {
			return fmt.Errorf("%w : %s n'est pas un fichier ordinaire", errDossierNonSur, p)
		}
		if p != exe && !fi.IsDir() {
			return fmt.Errorf("%w : %s n'est pas un dossier", errDossierNonSur, p)
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("%w : propriétaire de %s inconnu", errDossierNonSur, p)
		}
		if int(st.Uid) != uid && st.Uid != 0 {
			return fmt.Errorf("%w : %s appartient à un autre compte", errDossierNonSur, p)
		}
		m := fi.Mode().Perm()
		if m&0o002 != 0 || (m&0o020 != 0 && int(st.Gid) != gid) {
			return fmt.Errorf("%w : %s est modifiable par d'autres comptes", errDossierNonSur, p)
		}
		if p == "/" {
			return nil
		}
	}
}

// ecrireAtomique écrit un fichier 0600 par renommage : jamais à moitié écrit,
// et un lien symbolique déjà présent à cet endroit est remplacé, pas suivi.
func ecrireAtomique(p string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(p), ".fpc-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// notifier envoie une notification de bureau. Le texte peut venir du serveur
// (message d'erreur) : le corps d'une notification accepte un sous-ensemble de
// balises, donc &, < et > y sont échappés (le titre est du texte brut), et
// « -- » empêche un texte commençant par « - » d'être lu comme une option.
func notifier(title, text string, warn bool) {
	args := []string{"-a", AppName}
	if warn {
		args = append(args, "-u", "critical")
	}
	args = append(args, "--", title, sansBalises(text))
	go func() { _ = exec.Command("notify-send", args...).Run() }()
}

var echappeBalises = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func sansBalises(s string) string { return echappeBalises.Replace(s) }

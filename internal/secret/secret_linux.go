//go:build linux

package secret

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Linux : Secret Service (gnome-keyring, KWallet) via secret-tool. Si l'outil
// manque, un fichier 0600 dans le dossier de configuration prend le relais.
// L'environnement WOWSYNC_TOKEN reste prioritaire pour les tests de bout en bout.

func Set(token string) error {
	clean, ok := Normalise(token)
	if !ok {
		return ErrAbsent
	}
	return writeBlob(Target, clean)
}

func Get() (string, error) {
	if t, ok := Normalise(os.Getenv("WOWSYNC_TOKEN")); ok {
		return t, nil
	}
	if t, err := read(Target); err == nil {
		return t, nil
	}
	t, err := read(LegacyTarget)
	if err != nil {
		return "", ErrAbsent
	}
	if Set(t) == nil {
		_ = remove(LegacyTarget)
	}
	return t, nil
}

func Delete() error {
	err := remove(Target)
	if err2 := remove(LegacyTarget); err == nil {
		err = err2
	}
	return err
}

func secretTool() string {
	p, err := exec.LookPath("secret-tool")
	if err != nil {
		return ""
	}
	return p
}

// delaiOutil borne chaque appel à secret-tool : un trousseau verrouillé peut
// ouvrir une demande de déverrouillage, qui ne doit pas bloquer le compagnon.
const delaiOutil = 30 * time.Second

func outil(entree string, args ...string) ([]byte, error) {
	tool := secretTool()
	if tool == "" {
		return nil, exec.ErrNotFound
	}
	ctx, cancel := context.WithTimeout(context.Background(), delaiOutil)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, args...)
	if entree != "" {
		cmd.Stdin = strings.NewReader(entree) // jamais dans argv (visible dans /proc)
	}
	return cmd.Output()
}

func read(name string) (string, error) {
	if out, err := outil("", "lookup", "service", "forever-pulse", "account", name); err == nil {
		if t := strings.TrimSpace(string(out)); t != "" {
			return t, nil
		}
	}
	p, err := fallbackPath(name)
	if err != nil {
		return "", ErrAbsent
	}
	b, err := lirePrive(p)
	if err != nil {
		return "", ErrAbsent
	}
	return strings.TrimSpace(string(b)), nil
}

// lirePrive lit le fichier de secours seulement s'il est un fichier ordinaire
// (pas un lien), à l'utilisateur, et lisible par lui seul : un fichier posé par
// un autre compte ou élargi n'est jamais pris pour un jeton.
func lirePrive(p string) ([]byte, error) {
	f, err := os.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.Mode().IsRegular() || !ok || int(st.Uid) != os.Getuid() || fi.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("coffre Linux : %s n'est pas un fichier privé de l'utilisateur", p)
	}
	return io.ReadAll(io.LimitReader(f, 64<<10))
}

func remove(name string) error {
	var errOutil error
	if secretTool() != "" {
		if _, err := outil("", "clear", "service", "forever-pulse", "account", name); err != nil {
			errOutil = fmt.Errorf("coffre du système : %w", err)
		}
	}
	p, err := fallbackPath(name)
	if err != nil {
		return errOutil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return errOutil
}

func writeBlob(name, value string) error {
	p, errChemin := fallbackPath(name)
	if secretTool() != "" {
		if _, err := outil(value, "store", "--label", "Forever Pulse Companion", "service", "forever-pulse", "account", name); err == nil {
			// Le trousseau a le jeton : une ancienne copie en clair ne doit pas rester.
			if errChemin == nil {
				if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
					return fmt.Errorf("coffre Linux : %w", err)
				}
			}
			return nil
		}
	}
	if errChemin != nil {
		return errChemin
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// MkdirAll ne resserre pas un dossier existant : il est remis en privé, et
	// refusé s'il appartient à un autre compte.
	if err := DossierPrive(dir); err != nil {
		return err
	}
	// Écriture atomique : fichier temporaire 0600 dans le même dossier, puis rename.
	f, err := os.CreateTemp(dir, ".tok-*")
	if err != nil {
		return fmt.Errorf("coffre Linux : %w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Chmod(0o600); err != nil {
		f.Close()
		return fmt.Errorf("coffre Linux : %w", err)
	}
	if _, err := f.WriteString(value); err != nil {
		f.Close()
		return fmt.Errorf("coffre Linux : %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("coffre Linux : %w", err)
	}
	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("coffre Linux : %w", err)
	}
	return nil
}

// DossierPrive vérifie que dir est un vrai dossier (pas un lien) de
// l'utilisateur, puis le passe en 0700. Sert au coffre de secours et au dossier
// de données du compagnon (jeton, base, journal, socket d'instance).
func DossierPrive(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("dossier privé : %w", err)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.IsDir() || !ok || int(st.Uid) != os.Getuid() {
		return fmt.Errorf("dossier privé : %s n'est pas un dossier de l'utilisateur", dir)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("dossier privé : %w", err)
	}
	return nil
}

// fallbackPath : fichier de secours dans le dossier de configuration de
// l'utilisateur. Sans dossier de configuration connu, pas de secours : jamais
// dans un dossier partagé comme /tmp, où un autre compte pourrait poser un jeton.
func fallbackPath(name string) (string, error) {
	base, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(base) {
		return "", fmt.Errorf("coffre Linux : dossier de configuration introuvable (HOME ou XDG_CONFIG_HOME)")
	}
	sum := sha256.Sum256([]byte(name))
	return filepath.Join(base, "ForeverPulse", "Companion", "cles", hex.EncodeToString(sum[:])+".tok"), nil
}

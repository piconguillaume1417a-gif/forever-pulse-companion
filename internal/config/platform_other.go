//go:build !windows

package config

import (
	"os"
	"path/filepath"
)

func defaultWowDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join("Games", "World of Warcraft")
	}
	return filepath.Join(home, "Games", "World of Warcraft")
}

// La mise à jour automatique reste Windows seulement dans cette version.
func defaultAutoUpdate() bool { return false }

// Lancer à la connexion : décoché par défaut hors Windows. L'archive Linux peut
// être lancée depuis Téléchargements ou un dossier temporaire ; l'utilisateur
// coche la case une fois le programme rangé à sa place.
func defaultStartAtLogin() bool { return false }

func commentaireDemarrage() string {
	return "# Lancer à la connexion (XDG autostart sous Linux, clé HKCU sous Windows)."
}

func commentaireMaj() string {
	return "# Mise à jour automatique : désactivée sous Linux dans cette version (Windows seulement)."
}

// migreCheminWindows corrige un config.toml repris de Windows : un dossier sur un
// lecteur (« C:\... », « D:\... ») est remplacé par le défaut de la plateforme, le
// lancement à la connexion, choisi sous Windows, repasse au défaut Linux, et la
// mise à jour automatique, Windows seulement, est coupée. Vrai si c a changé.
func migreCheminWindows(_ string, c *Config) (bool, error) {
	migre := false
	if cheminWindows(c.WowDir) {
		c.WowDir = defaultWowDir()
		c.StartWithWindows = defaultStartAtLogin()
		migre = true
	}
	if c.AutoUpdate {
		c.AutoUpdate = false
		migre = true
	}
	return migre, nil
}

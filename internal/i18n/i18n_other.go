//go:build !windows

package i18n

// Hors Windows, les rares textes qui nomment Windows sont remplacés par ceux de
// textesHorsWindows (textes_linux.go) : les fichiers textes_*.go restent ceux du
// Compagnon Windows.
func init() { appliquerHorsWindows() }

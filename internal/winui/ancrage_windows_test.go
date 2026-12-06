package winui

import "testing"

// Espace de travail 1920×1040 (barre des tâches de 40 px en bas), fenêtre posée
// par coinHorloge à 12 px au-dessus de la barre.
const (
	waT, waB = int32(0), int32(1040)
	marge    = int32(12)
)

// Retour Discord du 3 décembre 2026 : « Tout afficher » puis « Afficher moins »
// laissait un vide entre la fenêtre et la barre des tâches.
func TestAfficherMoinsRestePresDeLaBarre(t *testing.T) {
	x, petite, grande := int32(1500), int32(600), int32(900)
	haut := waB - marge - petite
	var a ancrage

	y, a := placerHauteur(a, x, haut, haut+petite, grande, waT, waB)
	if y+grande != waB-marge {
		t.Fatalf("dépliée : bas %d, attendu %d", y+grande, waB-marge)
	}
	y, _ = placerHauteur(a, x, y, y+grande, petite, waT, waB)
	if y != haut {
		t.Fatalf("repliée : haut %d, attendu %d (position d'origine)", y, haut)
	}
}

// Liste dépliée plus haute que l'espace de travail : la fenêtre est recadrée en
// haut, puis revient exactement à sa place en se repliant.
func TestRepliApresRecadrageRevientALaPlace(t *testing.T) {
	x, petite, pleine := int32(1500), int32(600), waB-waT
	haut := waB - marge - petite
	var a ancrage

	y, a := placerHauteur(a, x, haut, haut+petite, pleine, waT, waB)
	if y != waT {
		t.Fatalf("pleine hauteur : haut %d, attendu %d", y, waT)
	}
	y, _ = placerHauteur(a, x, y, y+pleine, petite, waT, waB)
	if y != haut {
		t.Fatalf("repliée : haut %d, attendu %d", y, haut)
	}
}

// Barre des tâches en haut : la fenêtre reste collée en haut dans les deux sens.
func TestBarreEnHautGardeLeHaut(t *testing.T) {
	const hautT, basT = int32(40), int32(1080)
	x, petite, pleine := int32(1500), int32(600), basT-hautT
	haut := hautT + marge
	var a ancrage

	y, a := placerHauteur(a, x, haut, haut+petite, pleine, hautT, basT)
	if y != hautT {
		t.Fatalf("pleine hauteur : haut %d, attendu %d", y, hautT)
	}
	y, _ = placerHauteur(a, x, y, y+pleine, petite, hautT, basT)
	if y != haut {
		t.Fatalf("repliée : haut %d, attendu %d", y, haut)
	}
}

// Fenêtre déplacée par le joueur entre deux clics : l'ancrage retenu est oublié
// et recalculé depuis la nouvelle place (ici plus près du haut : le haut reste).
func TestFenetreDeplaceeOublieLAncrage(t *testing.T) {
	x, petite, grande := int32(1500), int32(600), int32(900)
	haut := waB - marge - petite
	var a ancrage

	_, a = placerHauteur(a, x, haut, haut+petite, grande, waT, waB)
	deplacee := int32(50) // le joueur a monté la fenêtre dépliée
	y, _ := placerHauteur(a, x, deplacee, deplacee+grande, petite, waT, waB)
	if y != deplacee {
		t.Fatalf("après déplacement : haut %d, attendu %d", y, deplacee)
	}
}

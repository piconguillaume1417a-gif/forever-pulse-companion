package winui

// Ancrage vertical de la fenêtre quand sa hauteur change (« Tout afficher »,
// « Afficher moins », périmètre ajouté). La fenêtre s'ouvre collée à la barre
// des tâches ; elle doit le rester dans les deux sens. Avant la rc.20, le bord
// haut restait fixe : en se repliant, la fenêtre remontait et laissait un vide
// au-dessus de la barre des tâches (retour Discord du 3 décembre 2026).

// ancrage : bord à garder fixe, retenu entre deux redimensionnements tant que la
// fenêtre n'a pas bougé. bord est le bas voulu (parBas) ou le haut voulu.
type ancrage struct {
	valide bool
	x, y   int32 // coin haut gauche posé par le dernier redimensionnement
	parBas bool
	bord   int32
}

// ancreParBas : la fenêtre est-elle plus près du bas que du haut de l'espace de
// travail ? À égalité (fenêtre aussi haute que l'espace), le côté de la barre des
// tâches décide : en haut si l'espace de travail commence plus bas que 0.
func ancreParBas(haut, bas, waT, waB int32) bool {
	dHaut, dBas := haut-waT, waB-bas
	if dBas != dHaut {
		return dBas < dHaut
	}
	return waT <= 0
}

// placerHauteur : nouveau haut de la fenêtre, de hauteur extérieure wh, dont le
// rectangle actuel est (x, haut)–bas. a est l'ancrage retenu ; il est réutilisé
// si la fenêtre n'a pas été déplacée depuis, sinon recalculé. Le bord retenu est
// celui d'avant tout recadrage : replier une liste dépliée en plein écran remet
// la fenêtre exactement où elle était.
func placerHauteur(a ancrage, x, haut, bas, wh, waT, waB int32) (int32, ancrage) {
	if !a.valide || a.x != x || a.y != haut {
		a.parBas = ancreParBas(haut, bas, waT, waB)
		a.bord = haut
		if a.parBas {
			a.bord = bas
		}
	}
	y := a.bord
	if a.parBas {
		y = a.bord - wh
	}
	if y+wh > waB {
		y = waB - wh
	}
	if y < waT {
		y = waT
	}
	a.valide, a.x, a.y = true, x, y
	return y, a
}

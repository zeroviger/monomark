// SPDX-License-Identifier: GPL-3.0-or-later
//
// Monomark, appunti in Markdown per il desktop Linux.
// Copyright (C) 2026 Giuseppe Solla (zeroviger)
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package finestra

import (
	"slices"
	"testing"

	"monomark/internal/lingua"
	"monomark/internal/tema"
)

// La stampa deve definire ogni colore del tema: un nome mancante finirebbe
// nel markup Pango come colore sconosciuto e la pagina non si vedrebbe.
func TestColoriStampa(t *testing.T) {
	for nome := range tema.Predefiniti() {
		if _, ok := coloriStampa[nome]; !ok {
			t.Errorf("manca il colore di stampa %q", nome)
		}
	}
	for nome := range coloriStampa {
		if _, ok := tema.Predefiniti()[nome]; !ok {
			t.Errorf("colore di stampa in più: %q", nome)
		}
	}
}

func TestTestoPiede(t *testing.T) {
	lingua.ImpostaItaliano(true)
	defer lingua.ImpostaItaliano(lingua.DelSistema())
	for formato, atteso := range map[string]string{
		tema.NumeroNessuno: "",
		tema.NumeroSolo:    "2",
		tema.NumeroTotale:  "2 / 5",
		tema.NumeroPagina:  "Pagina 2 di 5",
		tema.NumeroTitolo:  "Appunti · 2 / 5",
	} {
		if got := testoPiede(formato, "Appunti", 2, 5); got != atteso {
			t.Errorf("%s: %q, atteso %q", formato, got, atteso)
		}
	}
}

// Una tabella che sta tra i margini tiene le sue colonne; una più larga
// le stringe, ma le colonne strette restano intere.
func TestLarghezzeColonne(t *testing.T) {
	if got := larghezzeColonne([]float64{50, 80}, 300); !slices.Equal(got, []float64{50, 80}) {
		t.Errorf("sta già: %v", got)
	}
	got := larghezzeColonne([]float64{60, 900, 50, 500}, 500)
	if !slices.Equal(got, []float64{60, 195, 50, 195}) {
		t.Errorf("da stringere: %v", got)
	}
}

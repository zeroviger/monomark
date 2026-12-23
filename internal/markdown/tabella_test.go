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

package markdown

import (
	"slices"
	"testing"
)

func TestCliccata(t *testing.T) {
	var o []Ordine
	o = Cliccata(o, 1, false)
	if !slices.Equal(o, []Ordine{{1, false}}) {
		t.Fatalf("primo clic: %v", o)
	}
	o = Cliccata(o, 1, false)
	if !slices.Equal(o, []Ordine{{1, true}}) {
		t.Fatalf("secondo clic: %v", o)
	}
	o = Cliccata(o, 0, false)
	if !slices.Equal(o, []Ordine{{0, false}, {1, true}}) {
		t.Fatalf("altra colonna: %v", o)
	}
	o = Cliccata(o, 2, true)
	if !slices.Equal(o, []Ordine{{0, false}, {1, true}, {2, false}}) {
		t.Fatalf("Maiusc su una nuova colonna: %v", o)
	}
	o = Cliccata(o, 2, true)
	o = Cliccata(o, 2, true)
	if !slices.Equal(o, []Ordine{{0, false}, {1, true}}) {
		t.Fatalf("Maiusc due volte la toglie: %v", o)
	}
}

func TestOrdineRighe(t *testing.T) {
	tab := &Tabella{Testi: [][]string{
		{"Pere", "10"},
		{"mele", "2,5"},
		{"", "abc"},
		{"Arance", ""},
		{"banane", "2,5"},
	}}
	if got := tab.OrdineRighe([]Ordine{{0, false}}); !slices.Equal(got, []int{3, 4, 1, 0, 2}) {
		t.Errorf("per nome: %v", got)
	}
	// Numeri prima del testo, vuoti in fondo; a parità resta l'ordine scritto.
	if got := tab.OrdineRighe([]Ordine{{1, false}}); !slices.Equal(got, []int{1, 4, 0, 2, 3}) {
		t.Errorf("per numero: %v", got)
	}
	if got := tab.OrdineRighe([]Ordine{{1, true}, {0, false}}); !slices.Equal(got, []int{3, 2, 0, 4, 1}) {
		t.Errorf("decrescente, poi per nome: %v", got)
	}
	if got := tab.OrdineRighe(nil); !slices.Equal(got, []int{0, 1, 2, 3, 4}) {
		t.Errorf("senza ordine: %v", got)
	}
}

// Una tabella in cima alla nota ha anche le celle a parte, con
// l'intestazione, le righe completate e l'allineamento delle colonne.
func TestDatiTabella(t *testing.T) {
	pezzi := InPezzi("| Nome | **Prezzo** |\n| :--- | ---: |\n| Pane | 2 |\n| Latte |\n", nil)
	if len(pezzi) != 1 || pezzi[0].DatiTabella() == nil {
		t.Fatalf("pezzi: %+v", pezzi)
	}
	tab := pezzi[0].DatiTabella()
	if len(tab.Intestazione) != 2 || tab.Intestazione[1] != "<b>Prezzo</b>" {
		t.Errorf("intestazione: %q", tab.Intestazione)
	}
	if !slices.Equal(tab.Allineamenti, []string{"sinistra", "destra"}) {
		t.Errorf("allineamenti: %q", tab.Allineamenti)
	}
	if len(tab.Righe) != 2 || len(tab.Righe[1]) != 2 || tab.Testi[1][0] != "Latte" || tab.Testi[0][1] != "2" {
		t.Errorf("righe: %q, testi: %q", tab.Righe, tab.Testi)
	}
	if pezzi[0].Markup() == "" {
		t.Error("manca il markup per la stampa")
	}
}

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
	"strconv"
	"strings"
)

// Tabella è una tabella del Markdown divisa in celle, perché l'anteprima la
// disegni come Strata: intestazione cliccabile per ordinare, righe tra le
// celle. La stampa usa invece il markup del pezzo, disegnato con i
// caratteri.
type Tabella struct {
	Intestazione []string   // markup Pango di ogni colonna
	Righe        [][]string // markup Pango delle celle, tutte lunghe come l'intestazione
	Testi        [][]string // testo semplice delle celle, per ordinare
	Allineamenti []string   // per colonna: "", "sinistra", "centro" o "destra"
}

// Ordine è una colonna su cui ordinare le righe.
type Ordine struct {
	Colonna     int
	Decrescente bool
}

// Cliccata restituisce l'ordinamento dopo un clic sull'intestazione della
// colonna, come in Strata. Un clic ordina per quella colonna, crescente;
// un altro clic la inverte. Con Maiusc la colonna si aggiunge alle altre
// (crescente, poi decrescente, poi tolta); sulla prima la inverte.
func Cliccata(ordine []Ordine, colonna int, maiusc bool) []Ordine {
	i := slices.IndexFunc(ordine, func(o Ordine) bool { return o.Colonna == colonna })
	out := slices.Clone(ordine)
	switch {
	case !maiusc && i == 0:
		out[0].Decrescente = !out[0].Decrescente
	case !maiusc:
		if i > 0 {
			out = slices.Delete(out, i, i+1)
		}
		out = slices.Insert(out, 0, Ordine{Colonna: colonna})
	case i == 0:
		out[0].Decrescente = !out[0].Decrescente
	case i > 0 && !out[i].Decrescente:
		out[i].Decrescente = true
	case i > 0:
		out = slices.Delete(out, i, i+1)
	default:
		out = append(out, Ordine{Colonna: colonna})
	}
	return out
}

// OrdineRighe restituisce gli indici delle righe nell'ordine richiesto; a
// parità resta l'ordine del Markdown. I numeri (anche con la virgola
// decimale) vanno prima del testo e si confrontano come numeri, il testo
// senza distinguere maiuscole e minuscole, le celle vuote in fondo.
func (t *Tabella) OrdineRighe(ordine []Ordine) []int {
	indici := make([]int, len(t.Testi))
	for i := range indici {
		indici[i] = i
	}
	slices.SortStableFunc(indici, func(a, b int) int {
		for _, o := range ordine {
			c := confronta(cella(t.Testi[a], o.Colonna), cella(t.Testi[b], o.Colonna))
			if o.Decrescente {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
	return indici
}

func cella(riga []string, colonna int) string {
	if colonna < len(riga) {
		return strings.TrimSpace(riga[colonna])
	}
	return ""
}

// confronta mette prima i numeri, poi il testo, poi le celle vuote.
func confronta(a, b string) int {
	tipo := func(s string) (int, float64) {
		if s == "" {
			return 2, 0
		}
		if n, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64); err == nil {
			return 0, n
		}
		return 1, 0
	}
	ta, na := tipo(a)
	tb, nb := tipo(b)
	switch {
	case ta != tb:
		return ta - tb
	case ta == 0 && na < nb:
		return -1
	case ta == 0 && na > nb:
		return 1
	case ta == 1:
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	}
	return 0
}

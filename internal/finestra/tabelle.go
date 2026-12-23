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
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"

	"monomark/internal/markdown"
)

// widgetTabella disegna una tabella dell'anteprima come Strata: riquadro
// con il bordo arrotondato, intestazione su un fondo suo, righe tra le
// celle. Un clic sull'intestazione ordina per quella colonna, un altro
// clic inverte l'ordine, Maiusc+clic aggiunge la colonna alle altre.
// Più larga dell'anteprima, le celle vanno a capo.
// L'ordine scelto vale finché si resta sulla nota (f.ordinamenti, per
// posizione della tabella nella nota): l'anteprima si ridisegna di
// continuo mentre si scrive e non deve perderlo. Il file non cambia.
func (f *finestra) widgetTabella(n int, t *markdown.Tabella, larghezza int) gtk.Widgetter {
	griglia := gtk.NewGrid()
	var dopoRiempi func() // rimisura la tabella, quando esiste

	allineamento := func(c int) float32 {
		switch t.Allineamenti[c] {
		case "centro":
			return 0.5
		case "destra":
			return 1
		}
		return 0
	}

	// Le celle vanno a capo quando la tabella è più larga dell'anteprima:
	// anche dentro una parola, se serve, perché niente resti tagliato.
	etichetta := func(markup string, c int) *gtk.Label {
		l := gtk.NewLabel("")
		l.SetMarkup(markup)
		l.SetWrap(true)
		l.SetWrapMode(pango.WrapWordChar)
		l.SetXAlign(allineamento(c))
		switch t.Allineamenti[c] {
		case "centro":
			l.SetJustify(gtk.JustifyCenter)
		case "destra":
			l.SetJustify(gtk.JustifyRight)
		}
		return l
	}
	// Classi comuni a ogni cella: la riga verticale a destra, tranne
	// nell'ultima colonna.
	classi := func(w gtk.Widgetter, c int) {
		b := gtk.BaseWidget(w)
		b.AddCSSClass("cella")
		if c+1 < len(t.Intestazione) {
			b.AddCSSClass("colonna-interna")
		}
	}

	var riempi func()
	riempi = func() {
		for figlio := griglia.FirstChild(); figlio != nil; figlio = griglia.FirstChild() {
			griglia.Remove(figlio)
		}
		ordine := f.ordinamenti[n]

		for c, markup := range t.Intestazione {
			etichetta := etichetta(markup, c)
			etichetta.SetHExpand(true)

			testata := gtk.NewBox(gtk.OrientationHorizontal, 6)
			testata.AddCSSClass("intestazione")
			classi(testata, c)
			testata.Append(etichetta)
			// Freccia solo sulla colonna principale, come in Strata.
			if len(ordine) > 0 && ordine[0].Colonna == c {
				testata.AddCSSClass("ordinata")
				freccia := gtk.NewLabel("↑")
				if ordine[0].Decrescente {
					freccia.SetText("↓")
				}
				freccia.AddCSSClass("freccia-ordine")
				testata.Append(freccia)
			}
			testata.SetCursorFromName("pointer")
			testata.SetTooltipText(tr("Clic: ordina per questa colonna, Maiusc+clic: aggiungila all'ordine"))

			clic := gtk.NewGestureClick()
			colonna := c
			clic.ConnectReleased(func(int, float64, float64) {
				maiusc := clic.CurrentEventState()&gdk.ShiftMask != 0
				f.ordinamenti[n] = markdown.Cliccata(f.ordinamenti[n], colonna, maiusc)
				// Dopo il ritorno dal segnale: riempi toglie anche questa testata.
				glib.IdleAdd(riempi)
			})
			testata.AddController(clic)
			griglia.Attach(testata, c, 0, 1, 1)
		}

		for r, indice := range t.OrdineRighe(ordine) {
			for c, markup := range t.Righe[indice] {
				cella := etichetta(markup, c)
				classi(cella, c)
				if r > 0 {
					cella.AddCSSClass("riga-sotto")
				}
				griglia.Attach(cella, c, r+1, 1, 1)
			}
		}
		if dopoRiempi != nil {
			dopoRiempi()
		}
	}
	riempi()

	riquadro := gtk.NewBox(gtk.OrientationVertical, 0)
	riquadro.AddCSSClass("tabella-md")
	riquadro.SetOverflow(gtk.OverflowHidden) // gli angoli arrotondati tagliano l'intestazione
	riquadro.Append(griglia)

	// GtkTextView dà ai widget nel testo solo la loro misura minima, che
	// con le celle che vanno a capo sarebbe strettissima: la larghezza va
	// chiesta esplicitamente, quella naturale della tabella ma mai oltre
	// l'anteprima, così le celle vanno a capo invece di essere tagliate. Si
	// misura quando il widget è nell'anteprima, cioè con lo stile applicato,
	// e di nuovo dopo un ordinamento (riempi).
	misura := func() {
		riquadro.SetSizeRequest(-1, -1)
		_, naturale, _, _ := riquadro.Measure(gtk.OrientationHorizontal, -1)
		riquadro.SetSizeRequest(min(naturale, larghezza), -1)
	}
	riquadro.ConnectRealize(misura)
	dopoRiempi = misura
	return riquadro
}

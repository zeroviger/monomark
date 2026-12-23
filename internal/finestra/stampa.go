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
	"fmt"
	"slices"
	"strconv"

	"github.com/diamondburned/gotk4/pkg/cairo"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"
	"github.com/diamondburned/gotk4/pkg/pangocairo"

	"monomark/internal/tema"

	"monomark/internal/markdown"
)

// Colori per la carta: stessi nomi del tema, ma testo scuro su bianco.
var coloriStampa = map[string]string{
	"background":         "#ffffff",
	"dark_background":    "#ffffff",
	"lighter_background": "#ebebeb",
	"selection":          "#dddddd",
	"foreground":         "#000000",
	"muted":              "#666666",
	"accent":             "#1a5fb4",
	"red":                "#a51d2d",
	"orange":             "#c64600",
	"yellow":             "#8a6100",
	"green":              "#26762f",
	"cyan":               "#0a6a85",
	"blue":               "#1c71d8",
	"magenta":            "#813d9c",
}

// carattereStampa è il carattere della stampa: lo stesso dell'editor (a
// larghezza fissa, così le tabelle restano allineate), a 10 punti o alla
// dimensione dell'editor, secondo le impostazioni.
func carattereStampa(imp tema.Impostazioni) string {
	famiglia := "JetBrains Mono"
	if imp.Famiglia != "" {
		famiglia = imp.Famiglia
	}
	return famiglia + " " + strconv.FormatFloat(imp.PuntiStampa(), 'f', -1, 64)
}

// Rientro del testo dentro lo sfondo dei blocchi di codice, in punti.
const marginiCodice = 8.0

// Spazio tra il testo e i bordi di una cella di tabella, in punti.
const (
	margineCellaX = 6.0
	margineCellaY = 3.0
)

// elementoStampa è una riga di testo, una riga di tabella, oppure uno
// spazio vuoto se riga e tabella sono nil. Con codice viene disegnato su
// fondo grigio a tutta larghezza.
type elementoStampa struct {
	riga     *pango.LayoutLine
	tabella  *rigaTabella
	altezza  float64
	baseline float64 // distanza dalla cima alla linea di base del testo
	x        float64 // scostamento della riga nel suo layout (rientro)
	codice   bool
}

// rigaTabella è una riga di una tabella stampata: una cella per colonna,
// già larga quanto la sua colonna e andata a capo se serve. Una riga non
// si divide tra due pagine.
type rigaTabella struct {
	celle        []*pango.Layout
	x, larghezze []float64 // inizio e larghezza di ogni colonna
	intestazione bool
}

// posizionato è un elemento con la sua altezza nella pagina.
type posizionato struct {
	elementoStampa
	y float64
}

// operazioneStampa prepara la stampa della nota formattata come
// nell'anteprima, divisa in pagine riga per riga.
func operazioneStampa(titolo, testo string) *gtk.PrintOperation {
	op := gtk.NewPrintOperation()
	op.SetJobName(titolo)
	op.SetEmbedPageSetup(true) // formato carta nella stessa finestra
	// Tutto il foglio: i margini sono quelli delle impostazioni, non quelli
	// predefiniti del formato carta.
	op.SetUseFullPage(true)

	imp := tema.LeggiImpostazioni()
	font := pango.FontDescriptionFromString(carattereStampa(imp))
	var (
		pagine  [][]posizionato
		layouts []*pango.Layout // tiene vive le righe fino alla fine

		// Area del testo dentro i margini, nelle unità del contesto:
		// angolo in alto a sinistra e misure.
		x0, y0, larghezza, altezza float64
	)

	op.ConnectBeginPrint(func(ctx *gtk.PrintContext) {
		m := imp.Margini
		orizzontale := func(cm float64) float64 { return cm / 2.54 * ctx.DPIX() }
		verticale := func(cm float64) float64 { return cm / 2.54 * ctx.DPIY() }
		x0, y0 = orizzontale(m.Sinistro), verticale(m.Alto)
		larghezza = ctx.Width() - x0 - orizzontale(m.Destro)
		altezza = ctx.Height() - y0 - verticale(m.Basso)

		nuovoLayout := func(markup string, larghezza float64) *pango.Layout {
			l := layoutStampa(ctx)
			l.SetFontDescription(font)
			l.SetWidth(pango.UnitsFromDouble(larghezza))
			l.SetWrap(pango.WrapWordChar)
			l.SetMarkup(markup)
			layouts = append(layouts, l)
			return l
		}

		// Una riga vuota tra i blocchi, alta come una riga di testo.
		_, h := nuovoLayout(" ", larghezza).PixelSize()
		spazio := float64(h)
		// Larghezza di un carattere, in unità Pango: è a larghezza fissa.
		carattere := nuovoLayout("M", -1)
		carattere.SetWidth(-1)
		larghezzaCarattere, _ := carattere.Size()

		var elementi []elementoStampa
		for i, p := range markdown.InPezzi(testo, coloriStampa) {
			if i > 0 {
				elementi = append(elementi, elementoStampa{altezza: spazio})
			}
			if p.Riga() {
				// Linea orizzontale: un sottile fondo grigio a tutta larghezza.
				elementi = append(elementi, elementoStampa{altezza: 1, codice: true})
				continue
			}
			if t := p.DatiTabella(); t != nil {
				elementi = append(elementi, righeTabella(t, larghezza, nuovoLayout)...)
				continue
			}
			l := larghezza
			if p.Codice() {
				l -= 2 * marginiCodice
				elementi = append(elementi, elementoStampa{altezza: marginiCodice, codice: true})
			}
			aggiungiRighe := func(layout *pango.Layout) {
				iter := layout.Iter()
				for {
					y0, y1 := iter.LineYrange()
					_, logico := iter.LineExtents()
					elementi = append(elementi, elementoStampa{
						riga:     iter.Line(),
						x:        pango.UnitsToDouble(logico.X()),
						altezza:  pango.UnitsToDouble(y1 - y0),
						baseline: pango.UnitsToDouble(iter.Baseline() - y0),
						codice:   p.Codice(),
					})
					if !iter.NextLine() {
						break
					}
				}
			}
			markup := p.SenzaImmagini(coloriStampa)
			if p.Codice() {
				aggiungiRighe(nuovoLayout(markup, l))
			} else {
				// Una riga alla volta, perché in un layout il rientro vale
				// per tutte: le voci d'elenco, le attività e le citazioni
				// che vanno a capo continuano sotto il testo, come
				// nell'anteprima (markdown.Rientro).
				for _, riga := range markdown.RigheMarkup(markup) {
					layout := nuovoLayout(riga, l)
					if n := markdown.Rientro(markdown.TestoMarkup(riga)); n > 0 {
						layout.SetIndent(-n * larghezzaCarattere)
					}
					aggiungiRighe(layout)
				}
			}
			if p.Codice() {
				elementi = append(elementi, elementoStampa{altezza: marginiCodice, codice: true})
			}
		}

		// Due righe in fondo restano per il piè di pagina, se c'è.
		perTesto := altezza
		if imp.NumeroPagina != tema.NumeroNessuno {
			perTesto -= 2 * spazio
		}
		pagine = impagina(elementi, perTesto)
		op.SetNPages(len(pagine))
	})

	op.ConnectDrawPage(func(ctx *gtk.PrintContext, n int) {
		cr := ctx.CairoContext()
		cr.Translate(x0, y0) // da qui in poi 0,0 è l'angolo dentro i margini
		for _, e := range pagine[n] {
			if e.tabella != nil {
				disegnaRigaTabella(cr, e)
				continue
			}
			if e.codice {
				// Leggera sovrapposizione: niente righe chiare tra una riga e l'altra.
				colore(cr, coloriStampa["lighter_background"])
				cr.Rectangle(0, e.y, larghezza, e.altezza+0.5)
				cr.Fill()
			}
			if e.riga != nil {
				x := 0.0
				if e.codice {
					x = marginiCodice
				}
				colore(cr, coloriStampa["foreground"])
				cr.MoveTo(x+e.x, e.y+e.baseline)
				pangocairo.ShowLayoutLine(cr, e.riga)
			}
		}

		// Piè di pagina: il numero nel formato e nella posizione scelti, in grigio.
		testoPiede := testoPiede(imp.NumeroPagina, titolo, n+1, len(pagine))
		if testoPiede == "" {
			return
		}
		piede := layoutStampa(ctx)
		piede.SetFontDescription(font)
		piede.SetWidth(pango.UnitsFromDouble(larghezza))
		piede.SetAlignment(allineamentoPiede(imp.PosizionePagina))
		piede.SetText(testoPiede)
		_, h := piede.PixelSize()
		colore(cr, coloriStampa["muted"])
		cr.MoveTo(0, altezza-float64(h))
		pangocairo.ShowLayout(cr, piede)
	})

	op.ConnectEndPrint(func(*gtk.PrintContext) {
		pagine, layouts = nil, nil
	})
	return op
}

// testoPiede è il piè di pagina della pagina n (da 1) su totale, nel
// formato scelto nelle impostazioni; vuoto se il numero non si stampa.
func testoPiede(formato, titolo string, n, totale int) string {
	switch formato {
	case tema.NumeroNessuno:
		return ""
	case tema.NumeroSolo:
		return strconv.Itoa(n)
	case tema.NumeroTotale:
		return fmt.Sprintf("%d / %d", n, totale)
	case tema.NumeroPagina:
		return trf("Pagina %d di %d", n, totale)
	}
	return fmt.Sprintf("%s · %d / %d", titolo, n, totale)
}

// allineamentoPiede traduce la posizione scelta per il numero di pagina.
func allineamentoPiede(posizione string) pango.Alignment {
	switch posizione {
	case tema.Sinistra:
		return pango.AlignLeft
	case tema.Destra:
		return pango.AlignRight
	}
	return pango.AlignCenter
}

// layoutStampa crea un layout per la carta. Pango arrotonda di solito la
// posizione dei caratteri a unità intere del contesto, che in stampa sono
// punti: a 12 pt JetBrains Mono avanzerebbe di 7 punti invece di 7,2 e le
// lettere risulterebbero strette. Sulla carta non serve arrotondare.
func layoutStampa(ctx *gtk.PrintContext) *pango.Layout {
	l := ctx.CreatePangoLayout()
	l.Context().SetRoundGlyphPositions(false)
	l.ContextChanged()
	return l
}

// righeTabella prepara una tabella per la carta come l'anteprima: le
// colonne prendono la loro larghezza naturale finché la tabella sta tra i
// margini, altrimenti si stringono (larghezzeColonne) e il testo delle
// celle va a capo. Senza, la tabella disegnata con i caratteri andrebbe a
// capo tutta intera, rompendo la cornice oltre il margine destro.
func righeTabella(t *markdown.Tabella, disponibile float64, nuovoLayout func(string, float64) *pango.Layout) []elementoStampa {
	righe := [][]string{}
	intestazione := make([]string, len(t.Intestazione))
	for c, m := range t.Intestazione {
		intestazione[c] = "<b>" + m + "</b>"
	}
	righe = append(righe, intestazione)
	righe = append(righe, t.Righe...)

	// Larghezza naturale di ogni colonna: la cella più larga, su una riga.
	naturali := make([]float64, len(intestazione))
	for _, riga := range righe {
		for c, m := range riga {
			l := nuovoLayout(m, -1)
			l.SetWidth(-1)
			w, _ := l.PixelSize()
			naturali[c] = max(naturali[c], float64(w)+2*margineCellaX)
		}
	}
	larghezze := larghezzeColonne(naturali, disponibile)
	x := make([]float64, len(larghezze))
	for c := 1; c < len(x); c++ {
		x[c] = x[c-1] + larghezze[c-1]
	}

	allineamenti := map[string]pango.Alignment{"centro": pango.AlignCenter, "destra": pango.AlignRight}
	var out []elementoStampa
	for i, riga := range righe {
		rt := &rigaTabella{x: x, larghezze: larghezze, intestazione: i == 0}
		alta := 0.0
		for c, m := range riga {
			l := nuovoLayout(m, max(1, larghezze[c]-2*margineCellaX))
			l.SetAlignment(allineamenti[t.Allineamenti[c]])
			_, h := l.PixelSize()
			alta = max(alta, float64(h))
			rt.celle = append(rt.celle, l)
		}
		out = append(out, elementoStampa{tabella: rt, altezza: alta + 2*margineCellaY})
	}
	return out
}

// larghezzeColonne restringe le colonne perché la tabella stia in
// disponibile: le colonne strette tengono la loro larghezza, lo spazio che
// resta si divide in parti uguali tra quelle larghe, che vanno a capo.
func larghezzeColonne(naturali []float64, disponibile float64) []float64 {
	out := slices.Clone(naturali)
	totale := 0.0
	for _, n := range naturali {
		totale += n
	}
	if totale <= disponibile || len(naturali) == 0 {
		return out
	}
	larghe := make([]bool, len(naturali))
	for i := range larghe {
		larghe[i] = true
	}
	resta, quante := disponibile, len(naturali)
	for cambiato := true; cambiato; {
		cambiato = false
		parte := resta / float64(quante)
		for i, n := range naturali {
			if larghe[i] && n <= parte {
				larghe[i], cambiato = false, true
				resta -= n
				quante--
			}
		}
	}
	for i := range out {
		if larghe[i] {
			out[i] = resta / float64(quante)
		}
	}
	return out
}

// disegnaRigaTabella disegna una riga di tabella: fondo grigio per
// l'intestazione, il testo delle celle e una cornice sottile per ognuna.
func disegnaRigaTabella(cr *cairo.Context, e posizionato) {
	t := e.tabella
	ultima := len(t.x) - 1
	totale := t.x[ultima] + t.larghezze[ultima]
	if t.intestazione {
		colore(cr, coloriStampa["lighter_background"])
		cr.Rectangle(0, e.y, totale, e.altezza)
		cr.Fill()
	}
	colore(cr, coloriStampa["foreground"])
	for c, l := range t.celle {
		cr.MoveTo(t.x[c]+margineCellaX, e.y+margineCellaY)
		pangocairo.ShowLayout(cr, l)
	}
	colore(cr, coloriStampa["muted"])
	cr.SetLineWidth(0.5)
	for c := range t.celle {
		cr.Rectangle(t.x[c], e.y, t.larghezze[c], e.altezza)
	}
	cr.Stroke()
}

// impagina distribuisce gli elementi in pagine alte al massimo altezza.
// Uno spazio vuoto non apre mai una pagina: in cima non serve.
func impagina(elementi []elementoStampa, altezza float64) [][]posizionato {
	pagine := [][]posizionato{nil}
	y := 0.0
	for _, e := range elementi {
		if y > 0 && y+e.altezza > altezza {
			if e.riga == nil && e.tabella == nil && !e.codice {
				continue
			}
			pagine = append(pagine, nil)
			y = 0
		}
		ultima := len(pagine) - 1
		pagine[ultima] = append(pagine[ultima], posizionato{e, y})
		y += e.altezza
	}
	return pagine
}

// colore imposta un colore "#rrggbb" come colore di disegno.
func colore(cr *cairo.Context, esadecimale string) {
	var r, g, b uint8
	fmt.Sscanf(esadecimale, "#%02x%02x%02x", &r, &g, &b)
	cr.SetSourceRGB(float64(r)/255, float64(g)/255, float64(b)/255)
}

// stampa apre la finestra di stampa di sistema per la nota corrente; da lì
// si può anche salvare in PDF.
func (f *finestra) stampa() {
	if f.corrente == nil {
		return
	}
	op := operazioneStampa(f.corrente.Titolo(), f.corrente.Testo())
	risultato, err := op.Run(gtk.PrintOperationActionPrintDialog, &f.win.Window)
	switch {
	case err != nil:
		f.stato.SetText(trf("Errore di stampa: %s", err))
	case risultato == gtk.PrintOperationResultApply:
		f.stato.SetText(tr("Inviata alla stampa"))
	}
}

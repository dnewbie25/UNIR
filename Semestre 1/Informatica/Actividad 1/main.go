// Buscador de imágenes de la NASA con carrusel.
// Usa únicamente el endpoint GET /search?q={q} de https://images-api.nasa.gov
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	apiURL      = "https://images-api.nasa.gov/search"
	maxImagenes = 3
)

// Estructuras mínimas de la respuesta JSON del endpoint /search.
type respuesta struct {
	Collection struct {
		Items []struct {
			Data []struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			} `json:"data"`
			Links []struct {
				Href   string `json:"href"`
				Render string `json:"render"`
			} `json:"links"`
		} `json:"items"`
	} `json:"collection"`
}

// Diapositiva es un elemento del carrusel.
type Diapositiva struct {
	Titulo      string
	Descripcion string
	Imagen      *fyne.StaticResource
}

var cliente = &http.Client{Timeout: 20 * time.Second}

func obtener(u string) ([]byte, error) {
	resp, err := cliente.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("el servidor respondió %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// buscar consulta /search?q={q} y devuelve las primeras 3 imágenes.
func buscar(q string) ([]Diapositiva, error) {
	// media_type=image evita que los primeros resultados sean video o audio.
	cuerpo, err := obtener(apiURL + "?media_type=image&q=" + url.QueryEscape(q))
	if err != nil {
		return nil, err
	}
	var r respuesta
	if err := json.Unmarshal(cuerpo, &r); err != nil {
		return nil, err
	}

	var res []Diapositiva
	for _, it := range r.Collection.Items {
		if len(res) == maxImagenes {
			break
		}
		if len(it.Data) == 0 {
			continue
		}
		// Se prefiere ~medium; si no existe, cualquier imagen disponible.
		var href string
		for _, l := range it.Links {
			if l.Render != "image" {
				continue
			}
			if strings.Contains(l.Href, "~medium.") {
				href = l.Href
				break
			}
			if href == "" {
				href = l.Href
			}
		}
		if href == "" {
			continue
		}
		datos, err := obtener(href)
		if err != nil {
			continue
		}
		res = append(res, Diapositiva{
			Titulo:      it.Data[0].Title,
			Descripcion: it.Data[0].Description,
			Imagen:      fyne.NewStaticResource(it.Data[0].Title, datos),
		})
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("no se encontraron imágenes para %q", q)
	}
	return res, nil
}

func main() {
	a := app.New()
	w := a.NewWindow("Galaxias NASA")

	entrada := widget.NewEntry()
	entrada.SetPlaceHolder("Palabra a buscar (ej. galaxy)")
	boton := widget.NewButton("Buscar", nil)

	imagen := canvas.NewImageFromResource(nil)
	imagen.FillMode = canvas.ImageFillContain
	imagen.SetMinSize(fyne.NewSize(420, 300))

	titulo := widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	titulo.Wrapping = fyne.TextWrapWord
	estado := widget.NewLabelWithStyle("Escribe una palabra y presiona Buscar.", fyne.TextAlignCenter, fyne.TextStyle{})
	descripcion := widget.NewLabel("")
	descripcion.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(descripcion)
	scroll.SetMinSize(fyne.NewSize(420, 110))

	var slides []Diapositiva
	idx := 0

	anterior := widget.NewButton("◀", nil)
	siguiente := widget.NewButton("▶", nil)
	anterior.Disable()
	siguiente.Disable()

	mostrar := func() {
		s := slides[idx]
		imagen.Resource = s.Imagen
		imagen.Refresh()
		titulo.SetText(s.Titulo)
		descripcion.SetText(s.Descripcion)
		scroll.ScrollToTop()
		estado.SetText(fmt.Sprintf("Imagen %d de %d", idx+1, len(slides)))
	}
	anterior.OnTapped = func() {
		idx = (idx - 1 + len(slides)) % len(slides)
		mostrar()
	}
	siguiente.OnTapped = func() {
		idx = (idx + 1) % len(slides)
		mostrar()
	}

	hacerBusqueda := func() {
		q := strings.TrimSpace(entrada.Text)
		if q == "" {
			estado.SetText("Ingresa una palabra para buscar.")
			return
		}
		boton.Disable()
		anterior.Disable()
		siguiente.Disable()
		estado.SetText("Buscando…")
		go func() {
			res, err := buscar(q)
			fyne.Do(func() {
				boton.Enable()
				if err != nil {
					slides = nil
					imagen.Resource = nil
					imagen.Refresh()
					titulo.SetText("")
					descripcion.SetText("")
					estado.SetText("Error: " + err.Error())
					return
				}
				slides, idx = res, 0
				anterior.Enable()
				siguiente.Enable()
				mostrar()
			})
		}()
	}
	boton.OnTapped = hacerBusqueda
	entrada.OnSubmitted = func(string) { hacerBusqueda() }

	barra := container.NewBorder(nil, nil, nil, boton, entrada)
	carrusel := container.NewBorder(nil, nil, anterior, siguiente, imagen)
	w.SetContent(container.NewBorder(
		barra,
		container.NewVBox(estado),
		nil, nil,
		container.NewBorder(nil, container.NewVBox(titulo, scroll), nil, nil, carrusel),
	))
	w.Resize(fyne.NewSize(520, 560))
	w.ShowAndRun()
}

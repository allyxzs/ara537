package main

import (
	"fmt"
	"sort"
	"strings"
)

// graficoSVG: minutos restantes por gênero (demo), barras determinísticas.
func graficoSVG() string {
	ts := catalogoDemo()
	rest := map[string]int{}
	for _, t := range ts {
		rest[t.Genero] += t.MinutosRestantes()
	}
	var generos []string
	max := 1
	for g, v := range rest {
		generos = append(generos, g)
		if v > max {
			max = v
		}
	}
	sort.Slice(generos, func(i, j int) bool {
		if rest[generos[i]] != rest[generos[j]] {
			return rest[generos[i]] > rest[generos[j]]
		}
		return generos[i] < generos[j]
	})
	cores := []string{"#b3232a", "#e8a33d", "#2e6f8e", "#5b8c5a", "#7a4a8c", "#c96f2e", "#3d7ea6"}
	var b strings.Builder
	h := 70 + len(generos)*34
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`+"\n", h, h)
	b.WriteString(`<rect width="720" height="100%" fill="#171114"/>` + "\n")
	b.WriteString(`<text x="24" y="34" font-family="Georgia,serif" font-size="20" fill="#f3e2c7">ARA 537 Cinema — minutos restantes por gênero (demo)</text>` + "\n")
	for i, g := range generos {
		y := 56 + i*34
		w := rest[g] * 460 / max
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="13" fill="#f3e2c7">%s</text>`+"\n", y+15, g)
		fmt.Fprintf(&b, `<rect x="150" y="%d" width="%d" height="20" rx="3" fill="%s"/>`+"\n", y, w, cores[i%len(cores)])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#f3e2c7">%d min (%s)</text>`+"\n", 158+w, y+15, rest[g], formatarDuracao(rest[g]))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

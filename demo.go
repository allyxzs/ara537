package main

import "fmt"

// Catálogo fictício da demo — idêntico a exemplo/catalogo.json.
func catalogoDemo() []Titulo {
	return []Titulo{
		{"Noite Sem Lua", "filme", 2021, "drama", 118, 9.0, "assistido", 0, 0},
		{"Cidade de Vidro", "filme", 2019, "ficção", 132, 8.5, "assistido", 0, 0},
		{"O Último Trem", "filme", 2023, "drama", 104, 8.0, "assistido", 0, 0},
		{"Maré Alta", "serie", 2022, "drama", 52, 9.2, "assistindo", 8, 5},
		{"Robôs do Quintal", "filme", 2020, "animação", 95, 8.8, "quero", 0, 0},
		{"Sinfonia em Ré", "filme", 2018, "drama", 121, 9.4, "quero", 0, 0},
		{"Órbita Baixa", "serie", 2024, "ficção", 45, 8.9, "quero", 6, 0},
		{"Risada Contida", "filme", 2022, "comédia", 98, 7.6, "quero", 0, 0},
		{"Faroeste de Papel", "filme", 2017, "faroeste", 110, 8.2, "quero", 0, 0},
		{"Cartas ao Vento", "filme", 2023, "romance", 107, 7.9, "quero", 0, 0},
	}
}

func imprimirResumo(ts []Titulo) {
	e := estatisticas(ts)
	fmt.Printf("Catálogo: %d títulos (%d filmes, %d séries)\n", e.Total, e.Filmes, e.Series)
	fmt.Printf("Assistidos: %d · assistindo: %d · quero: %d\n", e.Assistidos, e.Assistindo, e.Quero)
	fmt.Printf("Tempo visto: %s (%d min) · restante: %s (%d min)\n",
		formatarDuracao(e.MinutosVistos), e.MinutosVistos, formatarDuracao(e.MinutosRestantes), e.MinutosRestantes)
	fmt.Printf("Nota média dos assistidos: %.2f\n", e.NotaMediaVistos)
	fmt.Print("Por gênero:")
	for _, g := range e.GenerosOrdenados {
		fmt.Printf(" %s=%d", g, e.PorGenero[g])
	}
	fmt.Println()
	for _, t := range ts {
		if t.Status == "assistindo" {
			fmt.Printf("Em andamento: %s — %d/%d episódios (%.1f%%), faltam %s\n",
				t.Titulo, t.Assistidos, t.Episodios, t.ProgressoPct(), formatarDuracao(t.MinutosRestantes()))
		}
	}
}

func rodarDemo() {
	ts := catalogoDemo()
	fmt.Println("ARA 537 Cinema — demo determinística (catálogo fictício local)")
	imprimirResumo(ts)
	fmt.Println("\nRecomendações (score = 0,6·nota + 0,4·afinidade do gênero):")
	for i, r := range recomendar(ts) {
		fmt.Printf("  %d. %s [%s] score %.2f — %s\n", i+1, r.Titulo, r.Genero, r.Score, r.Motivo)
	}
	m := maratona(ts, 300, "")
	fmt.Printf("\nMaratona de %s (mochila exata, maior nota total):\n", formatarDuracao(m.OrcamentoMin))
	for _, t := range m.Titulos {
		fmt.Printf("  - %s\n", t)
	}
	fmt.Printf("Total: %s de %s (sobra %s), nota somada %.1f\n",
		formatarDuracao(m.Minutos), formatarDuracao(m.OrcamentoMin), formatarDuracao(m.SobraMin), m.NotaTotal)
}

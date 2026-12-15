package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// Titulo é um filme ou série do catálogo pessoal (arquivo local do usuário).
type Titulo struct {
	Titulo      string  `json:"titulo"`
	Tipo        string  `json:"tipo"` // filme | serie
	Ano         int     `json:"ano"`
	Genero      string  `json:"genero"`
	DuracaoMin  int     `json:"duracaoMin"` // filme: duração; série: minutos por episódio
	Nota        float64 `json:"nota"`       // 0–10, nota pessoal ou esperada
	Status      string  `json:"status"`     // quero | assistindo | assistido
	Episodios   int     `json:"episodios,omitempty"`
	Assistidos  int     `json:"assistidos,omitempty"` // episódios já vistos (série)
}

func (t Titulo) MinutosTotais() int {
	if t.Tipo == "serie" && t.Episodios > 0 {
		return t.DuracaoMin * t.Episodios
	}
	return t.DuracaoMin
}

func (t Titulo) MinutosRestantes() int {
	switch t.Status {
	case "assistido":
		return 0
	case "assistindo":
		if t.Tipo == "serie" && t.Episodios > t.Assistidos {
			return t.DuracaoMin * (t.Episodios - t.Assistidos)
		}
		return t.MinutosTotais() / 2
	default:
		return t.MinutosTotais()
	}
}

func (t Titulo) ProgressoPct() float64 {
	if t.Status == "assistido" {
		return 100
	}
	if t.Tipo == "serie" && t.Episodios > 0 {
		return math.Round(float64(t.Assistidos)/float64(t.Episodios)*1000) / 10
	}
	if t.Status == "assistindo" {
		return 50
	}
	return 0
}

func validar(ts []Titulo) error {
	for i, t := range ts {
		if strings.TrimSpace(t.Titulo) == "" {
			return fmt.Errorf("item %d: titulo vazio", i)
		}
		if t.Tipo != "filme" && t.Tipo != "serie" {
			return fmt.Errorf("%s: tipo deve ser filme ou serie", t.Titulo)
		}
		if t.DuracaoMin <= 0 {
			return fmt.Errorf("%s: duracaoMin deve ser > 0", t.Titulo)
		}
		if t.Nota < 0 || t.Nota > 10 {
			return fmt.Errorf("%s: nota fora de 0–10", t.Titulo)
		}
		if t.Status != "quero" && t.Status != "assistindo" && t.Status != "assistido" {
			return fmt.Errorf("%s: status inválido %q", t.Titulo, t.Status)
		}
		if t.Assistidos < 0 || (t.Episodios > 0 && t.Assistidos > t.Episodios) {
			return fmt.Errorf("%s: assistidos fora do intervalo", t.Titulo)
		}
	}
	return nil
}

func carregarCatalogo(caminho string) ([]Titulo, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	var ts []Titulo
	if err := json.Unmarshal(b, &ts); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if err := validar(ts); err != nil {
		return nil, err
	}
	return ts, nil
}

type Estatisticas struct {
	Total            int            `json:"total"`
	Filmes           int            `json:"filmes"`
	Series           int            `json:"series"`
	Assistidos       int            `json:"assistidos"`
	Assistindo       int            `json:"assistindo"`
	Quero            int            `json:"quero"`
	MinutosVistos    int            `json:"minutosVistos"`
	MinutosRestantes int            `json:"minutosRestantes"`
	NotaMediaVistos  float64        `json:"notaMediaVistos"`
	PorGenero        map[string]int `json:"porGenero"`
	GenerosOrdenados []string       `json:"-"`
}

func estatisticas(ts []Titulo) Estatisticas {
	e := Estatisticas{PorGenero: map[string]int{}}
	somaNota, nNota := 0.0, 0
	for _, t := range ts {
		e.Total++
		if t.Tipo == "filme" {
			e.Filmes++
		} else {
			e.Series++
		}
		switch t.Status {
		case "assistido":
			e.Assistidos++
			e.MinutosVistos += t.MinutosTotais()
			somaNota += t.Nota
			nNota++
		case "assistindo":
			e.Assistindo++
			e.MinutosVistos += t.MinutosTotais() - t.MinutosRestantes()
		default:
			e.Quero++
		}
		e.MinutosRestantes += t.MinutosRestantes()
		e.PorGenero[t.Genero]++
	}
	if nNota > 0 {
		e.NotaMediaVistos = math.Round(somaNota/float64(nNota)*100) / 100
	}
	for g := range e.PorGenero {
		e.GenerosOrdenados = append(e.GenerosOrdenados, g)
	}
	sort.Slice(e.GenerosOrdenados, func(i, j int) bool {
		a, b := e.GenerosOrdenados[i], e.GenerosOrdenados[j]
		if e.PorGenero[a] != e.PorGenero[b] {
			return e.PorGenero[a] > e.PorGenero[b]
		}
		return a < b
	})
	return e
}

// afinidadeGenero: nota média dos assistidos por gênero (0 se nenhum).
func afinidadeGenero(ts []Titulo) map[string]float64 {
	soma, n := map[string]float64{}, map[string]int{}
	for _, t := range ts {
		if t.Status == "assistido" {
			soma[t.Genero] += t.Nota
			n[t.Genero]++
		}
	}
	out := map[string]float64{}
	for g := range soma {
		out[g] = soma[g] / float64(n[g])
	}
	return out
}

type Recomendacao struct {
	Titulo string  `json:"titulo"`
	Genero string  `json:"genero"`
	Score  float64 `json:"score"`
	Motivo string  `json:"motivo"`
}

// recomendar ordena os "quero" por score = 0,6*nota + 0,4*afinidade do gênero
// (afinidade neutra 5,0 quando o gênero ainda não foi assistido). Determinístico.
func recomendar(ts []Titulo) []Recomendacao {
	af := afinidadeGenero(ts)
	var out []Recomendacao
	for _, t := range ts {
		if t.Status != "quero" {
			continue
		}
		a, ok := af[t.Genero]
		motivo := fmt.Sprintf("gênero %s ainda sem histórico (afinidade neutra 5,0)", t.Genero)
		if ok {
			motivo = fmt.Sprintf("você avaliou %s com média %.1f", t.Genero, a)
		} else {
			a = 5
		}
		score := math.Round((0.6*t.Nota+0.4*a)*100) / 100
		out = append(out, Recomendacao{t.Titulo, t.Genero, score, motivo})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Titulo < out[j].Titulo
	})
	return out
}

type Maratona struct {
	OrcamentoMin int      `json:"orcamentoMin"`
	Genero       string   `json:"genero,omitempty"`
	Titulos      []string `json:"titulos"`
	Minutos      int      `json:"minutos"`
	SobraMin     int      `json:"sobraMin"`
	NotaTotal    float64  `json:"notaTotal"`
}

// maratona escolhe, entre os não assistidos, a combinação de maior nota total
// que cabe no orçamento de minutos — mochila 0/1 por programação dinâmica
// (peso = minutos restantes, valor = nota*10 arredondada). Exata, não gulosa.
func maratona(ts []Titulo, orcamento int, genero string) Maratona {
	var cand []Titulo
	for _, t := range ts {
		if t.Status == "assistido" || t.MinutosRestantes() <= 0 {
			continue
		}
		if genero != "" && !strings.EqualFold(t.Genero, genero) {
			continue
		}
		cand = append(cand, t)
	}
	sort.Slice(cand, func(i, j int) bool { return cand[i].Titulo < cand[j].Titulo })
	if orcamento < 0 {
		orcamento = 0
	}
	// dp[i][c] = melhor valor usando os i primeiros candidatos com c minutos.
	n := len(cand)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, orcamento+1)
	}
	for i := 1; i <= n; i++ {
		peso := cand[i-1].MinutosRestantes()
		valor := int(math.Round(cand[i-1].Nota * 10))
		for c := 0; c <= orcamento; c++ {
			dp[i][c] = dp[i-1][c]
			if peso <= c && dp[i-1][c-peso]+valor > dp[i][c] {
				dp[i][c] = dp[i-1][c-peso] + valor
			}
		}
	}
	m := Maratona{OrcamentoMin: orcamento, Genero: genero, Titulos: []string{}}
	c := orcamento
	for i := n; i >= 1; i-- {
		if dp[i][c] != dp[i-1][c] {
			t := cand[i-1]
			m.Titulos = append([]string{t.Titulo}, m.Titulos...)
			m.Minutos += t.MinutosRestantes()
			m.NotaTotal += t.Nota
			c -= t.MinutosRestantes()
		}
	}
	m.NotaTotal = math.Round(m.NotaTotal*10) / 10
	m.SobraMin = orcamento - m.Minutos
	return m
}

func formatarDuracao(min int) string {
	if min < 60 {
		return fmt.Sprintf("%dmin", min)
	}
	return fmt.Sprintf("%dh%02d", min/60, min%60)
}

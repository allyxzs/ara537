package main

import (
	"os"
	"strings"
	"testing"
)

func TestEstatisticasDemo(t *testing.T) {
	e := estatisticas(catalogoDemo())
	if e.Total != 10 || e.Filmes != 8 || e.Series != 2 || e.Assistidos != 3 || e.Assistindo != 1 || e.Quero != 6 {
		t.Fatalf("contagens inesperadas: %+v", e)
	}
	// vistos: 118+132+104 + 5*52=260 → 614; restantes: 3*52 + 95+121+270+98+110+107=957
	if e.MinutosVistos != 614 || e.MinutosRestantes != 957 {
		t.Fatalf("minutos vistos=%d restantes=%d", e.MinutosVistos, e.MinutosRestantes)
	}
	if e.NotaMediaVistos != 8.5 {
		t.Fatalf("nota média %v", e.NotaMediaVistos)
	}
	if e.PorGenero["drama"] != 4 {
		t.Fatalf("drama=%d", e.PorGenero["drama"])
	}
}

func TestProgressoSerie(t *testing.T) {
	for _, ti := range catalogoDemo() {
		if ti.Titulo == "Maré Alta" {
			if ti.ProgressoPct() != 62.5 || ti.MinutosRestantes() != 156 {
				t.Fatalf("progresso %.1f restantes %d", ti.ProgressoPct(), ti.MinutosRestantes())
			}
		}
	}
}

func TestRecomendarDeterministico(t *testing.T) {
	r := recomendar(catalogoDemo())
	if len(r) != 6 {
		t.Fatalf("esperava 6, veio %d", len(r))
	}
	// Sinfonia em Ré: 0,6*9,4 + 0,4*8,5 (média drama assistido (9+8)/2) = 5,64+3,40=9,04
	if r[0].Titulo != "Sinfonia em Ré" || r[0].Score != 9.04 {
		t.Fatalf("topo inesperado: %+v", r[0])
	}
	for i := 1; i < len(r); i++ {
		if r[i-1].Score < r[i].Score {
			t.Fatalf("fora de ordem em %d", i)
		}
	}
}

func TestMaratonaExata(t *testing.T) {
	m := maratona(catalogoDemo(), 300, "")
	if m.Minutos > 300 || m.SobraMin != 300-m.Minutos {
		t.Fatalf("maratona estourou: %+v", m)
	}
	// Ótimo conferido à mão: Robôs 95/8.8 + Sinfonia 121/9.4 = 216/18.2;
	// +nada ≤84; alternativa Sinfonia+Faroeste=231/17.6; Robôs+Risada+Cartas=300/24.3 ← ótimo
	if m.Minutos != 300 || m.NotaTotal != 24.3 || len(m.Titulos) != 3 {
		t.Fatalf("maratona não é o ótimo esperado: %+v", m)
	}
	// Filtro de gênero e orçamento zero.
	if g := maratona(catalogoDemo(), 300, "drama"); len(g.Titulos) == 0 {
		t.Fatal("maratona drama vazia")
	}
	if z := maratona(catalogoDemo(), 0, ""); len(z.Titulos) != 0 || z.Minutos != 0 {
		t.Fatalf("orçamento zero: %+v", z)
	}
}

func TestValidacaoECarregarExemplo(t *testing.T) {
	if err := validar([]Titulo{{Titulo: "X", Tipo: "livro", DuracaoMin: 10, Nota: 5, Status: "quero"}}); err == nil {
		t.Fatal("tipo inválido aceito")
	}
	ts, err := carregarCatalogo("exemplo/catalogo.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != len(catalogoDemo()) || ts[0].Titulo != catalogoDemo()[0].Titulo {
		t.Fatal("exemplo diverge da demo")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := graficoSVG(), graficoSVG()
	if a != b || !strings.Contains(a, "minutos restantes por gênero") {
		t.Fatal("gráfico não determinístico")
	}
	if _, err := os.Stat("assets/grafico.svg"); err == nil {
		disco, _ := os.ReadFile("assets/grafico.svg")
		if string(disco) != a {
			t.Fatal("assets/grafico.svg diverge do comando grafico")
		}
	}
}

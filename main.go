package main

import (
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 537 — Cinema (bilheteria pessoal local)
Uso:
  ara537 demo                     demonstração determinística offline
  ara537 catalogo [arquivo.json]  resumo do catálogo (padrão: exemplo da demo)
  ara537 recomendar [arquivo]     próximos títulos por score de afinidade
  ara537 maratona <min> [arquivo] melhor combinação que cabe no tempo
  ara537 grafico [arquivo.svg]    gráfico SVG (padrão: stdout)
  ara537 serve                    bilheteria em http://127.0.0.1:5370
  ara537 --version | --help`

func catalogoArg(args []string, i int) ([]Titulo, error) {
	if len(args) > i {
		return carregarCatalogo(args[i])
	}
	return catalogoDemo(), nil
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println(ajuda)
		return
	}
	var err error
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Println("ara537", versao)
	case "--help", "-h", "help":
		fmt.Println(ajuda)
	case "demo":
		rodarDemo()
	case "catalogo":
		var ts []Titulo
		if ts, err = catalogoArg(args, 1); err == nil {
			imprimirResumo(ts)
		}
	case "recomendar":
		var ts []Titulo
		if ts, err = catalogoArg(args, 1); err == nil {
			for i, r := range recomendar(ts) {
				fmt.Printf("%d. %s [%s] score %.2f — %s\n", i+1, r.Titulo, r.Genero, r.Score, r.Motivo)
			}
		}
	case "maratona":
		if len(args) < 2 {
			err = fmt.Errorf("uso: ara537 maratona <minutos> [arquivo.json]")
			break
		}
		var min int
		if min, err = strconv.Atoi(args[1]); err != nil || min < 0 {
			err = fmt.Errorf("minutos inválidos: %s", args[1])
			break
		}
		var ts []Titulo
		if ts, err = catalogoArg(args, 2); err == nil {
			m := maratona(ts, min, "")
			for _, t := range m.Titulos {
				fmt.Println("-", t)
			}
			fmt.Printf("Total: %s de %s (sobra %s), nota somada %.1f\n",
				formatarDuracao(m.Minutos), formatarDuracao(m.OrcamentoMin), formatarDuracao(m.SobraMin), m.NotaTotal)
		}
	case "grafico":
		if len(args) > 1 {
			err = os.WriteFile(args[1], []byte(graficoSVG()), 0o644)
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		err = servir()
	default:
		err = fmt.Errorf("comando desconhecido: %s\n%s", args[0], ajuda)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

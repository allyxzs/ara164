package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const Ajuda = `ARA 164 Gestão do Tempo — priorização e planejamento semanal realista.

Uso: ara164 <comando> [opções]

Comandos:
  demo                          demonstração offline (dados fictícios fixos)
  planejar ARQUIVO.json         matriz de Eisenhower + semana montada (JSON)
  grafico [ARQUIVO]             gera assets/grafico.svg (ou o caminho dado)
  serve [--porta N]             interface web em 127.0.0.1:1640
  --version / --help

Nada sai da máquina: planejamento 100% local, sem rede.
`

func imprimirJSON(valor any) {
	dados, _ := json.MarshalIndent(valor, "", "  ")
	fmt.Println(string(dados))
}

func executar(args []string) error {
	comando := "--help"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "--help", "-h", "help":
		fmt.Print(Ajuda)
	case "--version", "version":
		fmt.Printf("ara164 %s\n", Versao)
	case "demo":
		imprimirJSON(Demo())
	case "planejar":
		if len(args) < 2 {
			return fmt.Errorf("informe o arquivo JSON das tarefas")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		plano, err := Planejar(entrada)
		if err != nil {
			return err
		}
		imprimirJSON(plano)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if pai := filepath.Dir(destino); pai != "." {
			if err := os.MkdirAll(pai, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Printf("gráfico em %s\n", destino)
	case "serve":
		porta := Porta
		for i, a := range args {
			if a == "--porta" && i+1 < len(args) {
				if n, err := strconv.Atoi(args[i+1]); err == nil {
					porta = n
				}
			}
		}
		return Servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, Ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

package main

import "testing"

func TestQuadrantes(t *testing.T) {
	casos := []struct {
		tarefa   Tarefa
		esperado int
	}{
		{Tarefa{Titulo: "a", Impacto: 5, Urgencia: 5, Minutos: 10}, 1},
		{Tarefa{Titulo: "b", Impacto: 4, Urgencia: 3, Minutos: 10}, 2},
		{Tarefa{Titulo: "c", Impacto: 3, Urgencia: 4, Minutos: 10}, 3},
		{Tarefa{Titulo: "d", Impacto: 1, Urgencia: 1, Minutos: 10}, 4},
	}
	for _, c := range casos {
		if got := Quadrante(c.tarefa); got != c.esperado {
			t.Errorf("%s: quadrante %d, esperado %d", c.tarefa.Titulo, got, c.esperado)
		}
	}
}

func TestDemo(t *testing.T) {
	p := Demo()
	if len(p.Quadrantes["fazer"]) != 3 || len(p.Quadrantes["agendar"]) != 4 {
		t.Fatalf("quadrantes inesperados: %+v", p.Quadrantes)
	}
	if p.MinutosQuadrante["fazer"] != 240 || p.MinutosQuadrante["agendar"] != 160 {
		t.Fatalf("minutos inesperados: %+v", p.MinutosQuadrante)
	}
	if len(p.Delegar) != 2 || len(p.Eliminar) != 2 || len(p.NaoCoube) != 0 {
		t.Fatalf("delegar/eliminar/naoCoube: %v %v %v", p.Delegar, p.Eliminar, p.NaoCoube)
	}
	if p.PercentualImportante != 74 {
		t.Fatalf("percentual importante = %d, esperado 74", p.PercentualImportante)
	}
	// Q2 se espalha: terça a sexta têm uma tarefa importante cada.
	for i := 1; i < 5; i++ {
		if len(p.Semana[i].Tarefas) != 1 {
			t.Fatalf("dia %s deveria ter 1 tarefa Q2: %v", p.Semana[i].Dia, p.Semana[i].Tarefas)
		}
	}
	// Q1 primeiro: segunda começa pelo relatório trimestral.
	if p.Semana[0].Tarefas[0] != "Entregar relatório trimestral" {
		t.Fatalf("segunda deveria começar pelo Q1 maior: %v", p.Semana[0].Tarefas)
	}
	for _, dia := range p.Semana {
		if dia.Minutos > dia.Capacidade {
			t.Fatalf("dia %s estourou a capacidade", dia.Dia)
		}
	}
}

func TestCapacidadeRespeitadaENaoCoube(t *testing.T) {
	p, err := Planejar(Entrada{CapacidadeDiaMin: 60, Tarefas: []Tarefa{
		{Titulo: "Grande", Impacto: 5, Urgencia: 5, Minutos: 300},
		{Titulo: "Pequena", Impacto: 5, Urgencia: 5, Minutos: 30},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.NaoCoube) != 1 || p.NaoCoube[0] != "Grande" {
		t.Fatalf("esperava 'Grande' fora da semana: %v", p.NaoCoube)
	}
	if len(p.Alertas) == 0 {
		t.Fatal("esperava alerta de capacidade")
	}
}

func TestValidacao(t *testing.T) {
	if _, err := Planejar(Entrada{}); err == nil {
		t.Fatal("sem tarefas deveria falhar")
	}
	if _, err := Planejar(Entrada{Tarefas: []Tarefa{
		{Titulo: "x", Impacto: 9, Urgencia: 1, Minutos: 10}}}); err == nil {
		t.Fatal("impacto fora de 1–5 deveria falhar")
	}
	if _, err := Planejar(Entrada{Tarefas: []Tarefa{
		{Titulo: "x", Impacto: 3, Urgencia: 3, Minutos: 0}}}); err == nil {
		t.Fatal("minutos zero deveria falhar")
	}
}

func TestCapacidadePadrao(t *testing.T) {
	p, err := Planejar(Entrada{Tarefas: []Tarefa{
		{Titulo: "x", Impacto: 5, Urgencia: 2, Minutos: 30}}})
	if err != nil {
		t.Fatal(err)
	}
	if p.Semana[0].Capacidade != 240 {
		t.Fatalf("capacidade padrão = %d, esperado 240", p.Semana[0].Capacidade)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
}

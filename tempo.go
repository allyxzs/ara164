package main

import (
	"fmt"
	"sort"
	"strings"
)

const Versao = "1.0.0"
const Porta = 1640

// Tarefa da semana: impacto e urgência de 1 a 5, duração estimada em minutos.
type Tarefa struct {
	Titulo   string `json:"titulo"`
	Impacto  int    `json:"impacto"`
	Urgencia int    `json:"urgencia"`
	Minutos  int    `json:"minutos"`
}

// Quadrante de Eisenhower: 1 fazer, 2 agendar, 3 delegar, 4 eliminar.
func Quadrante(t Tarefa) int {
	importante := t.Impacto >= 4
	urgente := t.Urgencia >= 4
	switch {
	case importante && urgente:
		return 1
	case importante:
		return 2
	case urgente:
		return 3
	default:
		return 4
	}
}

var NomeQuadrante = map[int]string{
	1: "fazer", 2: "agendar", 3: "delegar", 4: "eliminar",
}

type Entrada struct {
	CapacidadeDiaMin int      `json:"capacidade_dia_min"`
	Tarefas          []Tarefa `json:"tarefas"`
}

type DiaPlano struct {
	Dia        string   `json:"dia"`
	Tarefas    []string `json:"tarefas"`
	Minutos    int      `json:"minutos"`
	Capacidade int      `json:"capacidade"`
	Livre      int      `json:"livre"`
}

type Plano struct {
	Agente               string              `json:"agente"`
	Referencia           string              `json:"referencia"`
	Quadrantes           map[string][]string `json:"quadrantes"`
	MinutosQuadrante     map[string]int      `json:"minutos_quadrante"`
	Semana               []DiaPlano          `json:"semana"`
	Delegar              []string            `json:"delegar"`
	Eliminar             []string            `json:"eliminar"`
	NaoCoube             []string            `json:"nao_coube"`
	PercentualImportante int                 `json:"percentual_importante"`
	Alertas              []string            `json:"alertas"`
}

var DiasSemana = []string{"segunda", "terça", "quarta", "quinta", "sexta"}

func Validar(e Entrada) error {
	if len(e.Tarefas) == 0 {
		return fmt.Errorf("nenhuma tarefa informada")
	}
	for i, t := range e.Tarefas {
		if strings.TrimSpace(t.Titulo) == "" {
			return fmt.Errorf("tarefa %d sem título", i+1)
		}
		if t.Impacto < 1 || t.Impacto > 5 || t.Urgencia < 1 || t.Urgencia > 5 {
			return fmt.Errorf("tarefa %q: impacto e urgência vão de 1 a 5", t.Titulo)
		}
		if t.Minutos <= 0 {
			return fmt.Errorf("tarefa %q: minutos precisa ser positivo", t.Titulo)
		}
	}
	return nil
}

// Planejar distribui Q1 (fazer) e Q2 (agendar) pelos dias úteis respeitando
// a capacidade diária; Q3 vira delegação e Q4, eliminação consciente.
func Planejar(e Entrada) (Plano, error) {
	if err := Validar(e); err != nil {
		return Plano{}, err
	}
	capacidade := e.CapacidadeDiaMin
	if capacidade <= 0 {
		capacidade = 240
	}
	plano := Plano{
		Agente:           "ara164",
		Referencia:       "2026-12-16",
		Quadrantes:       map[string][]string{"fazer": {}, "agendar": {}, "delegar": {}, "eliminar": {}},
		MinutosQuadrante: map[string]int{"fazer": 0, "agendar": 0, "delegar": 0, "eliminar": 0},
		Delegar:          []string{},
		Eliminar:         []string{},
		NaoCoube:         []string{},
		Alertas:          []string{},
	}
	var agendaveis []Tarefa
	total, importanteMin := 0, 0
	for _, t := range e.Tarefas {
		nome := NomeQuadrante[Quadrante(t)]
		plano.Quadrantes[nome] = append(plano.Quadrantes[nome], t.Titulo)
		plano.MinutosQuadrante[nome] += t.Minutos
		total += t.Minutos
		if t.Impacto >= 4 {
			importanteMin += t.Minutos
		}
		switch Quadrante(t) {
		case 1, 2:
			agendaveis = append(agendaveis, t)
		case 3:
			plano.Delegar = append(plano.Delegar, t.Titulo)
		case 4:
			plano.Eliminar = append(plano.Eliminar, t.Titulo)
		}
	}
	if total > 0 {
		plano.PercentualImportante = importanteMin * 100 / total
	}
	// Q1 primeiro; dentro do quadrante, maior impacto, depois urgência,
	// depois a tarefa mais curta (vitória rápida), título como desempate.
	sort.SliceStable(agendaveis, func(i, j int) bool {
		a, b := agendaveis[i], agendaveis[j]
		if Quadrante(a) != Quadrante(b) {
			return Quadrante(a) < Quadrante(b)
		}
		if a.Impacto != b.Impacto {
			return a.Impacto > b.Impacto
		}
		if a.Urgencia != b.Urgencia {
			return a.Urgencia > b.Urgencia
		}
		if a.Minutos != b.Minutos {
			return a.Minutos < b.Minutos
		}
		return a.Titulo < b.Titulo
	})
	dias := make([]DiaPlano, len(DiasSemana))
	for i, nome := range DiasSemana {
		dias[i] = DiaPlano{Dia: nome, Tarefas: []string{}, Capacidade: capacidade, Livre: capacidade}
	}
	for _, t := range agendaveis {
		// Q1 (urgente) entra no primeiro dia que cabe; Q2 (importante sem
		// pressa) se espalha pelo dia mais livre, para a semana respirar.
		escolhido := -1
		for i := range dias {
			if dias[i].Livre < t.Minutos {
				continue
			}
			if Quadrante(t) == 1 {
				escolhido = i
				break
			}
			if escolhido == -1 || dias[i].Livre > dias[escolhido].Livre {
				escolhido = i
			}
		}
		encaixou := escolhido >= 0
		if encaixou {
			dias[escolhido].Tarefas = append(dias[escolhido].Tarefas, t.Titulo)
			dias[escolhido].Minutos += t.Minutos
			dias[escolhido].Livre -= t.Minutos
		}
		if !encaixou {
			plano.NaoCoube = append(plano.NaoCoube, t.Titulo)
		}
	}
	plano.Semana = dias
	if plano.MinutosQuadrante["fazer"] > capacidade*2 {
		plano.Alertas = append(plano.Alertas,
			"Quadrante 'fazer' lotado: muita urgência importante — proteja o quadrante 'agendar' para a próxima semana não virar incêndio.")
	}
	if len(plano.NaoCoube) > 0 {
		plano.Alertas = append(plano.Alertas,
			fmt.Sprintf("%d tarefa(s) importante(s) não couberam na capacidade: renegocie prazo, delegue ou aumente a capacidade com honestidade.", len(plano.NaoCoube)))
	}
	if plano.PercentualImportante < 50 {
		plano.Alertas = append(plano.Alertas,
			"Menos da metade do tempo vai para o que é importante: revise delegar/eliminar antes de aceitar mais urgências.")
	}
	if len(plano.Alertas) == 0 {
		plano.Alertas = append(plano.Alertas,
			"Semana realista: o importante tem hora marcada e sobra margem para imprevistos.")
	}
	return plano, nil
}

func EntradaDemo() Entrada {
	return Entrada{
		CapacidadeDiaMin: 240,
		Tarefas: []Tarefa{
			{Titulo: "Entregar relatório trimestral", Impacto: 5, Urgencia: 5, Minutos: 120},
			{Titulo: "Responder cliente insatisfeito", Impacto: 4, Urgencia: 5, Minutos: 30},
			{Titulo: "Preparar apresentação de sexta", Impacto: 5, Urgencia: 4, Minutos: 90},
			{Titulo: "Planejar metas do próximo trimestre", Impacto: 5, Urgencia: 2, Minutos: 60},
			{Titulo: "Estudar inglês (sessão da semana)", Impacto: 4, Urgencia: 1, Minutos: 45},
			{Titulo: "Revisar finanças pessoais", Impacto: 4, Urgencia: 2, Minutos: 40},
			{Titulo: "Agendar exames de rotina", Impacto: 4, Urgencia: 3, Minutos: 15},
			{Titulo: "Remarcar reunião recorrente", Impacto: 2, Urgencia: 4, Minutos: 10},
			{Titulo: "Comprar material de escritório", Impacto: 1, Urgencia: 4, Minutos: 20},
			{Titulo: "Rolar rede social sem rumo", Impacto: 1, Urgencia: 1, Minutos: 50},
			{Titulo: "Reorganizar pastas antigas", Impacto: 2, Urgencia: 1, Minutos: 60},
		},
	}
}

func Demo() Plano {
	plano, _ := Planejar(EntradaDemo())
	return plano
}

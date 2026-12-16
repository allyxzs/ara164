package main

import "fmt"

// GraficoSVG gera o gráfico determinístico da demo: minutos por quadrante.
func GraficoSVG() string {
	plano := Demo()
	ordem := []struct{ chave, rotulo, cor string }{
		{"fazer", "1 · Fazer (importante + urgente)", "#2dd4bf"},
		{"agendar", "2 · Agendar (importante)", "#22d3ee"},
		{"delegar", "3 · Delegar (só urgente)", "#0ea5e9"},
		{"eliminar", "4 · Eliminar (nem um, nem outro)", "#475569"},
	}
	maximo := 1
	for _, o := range ordem {
		if plano.MinutosQuadrante[o.chave] > maximo {
			maximo = plano.MinutosQuadrante[o.chave]
		}
	}
	barras := ""
	for i, o := range ordem {
		valor := plano.MinutosQuadrante[o.chave]
		y := 96 + i*62
		largura := 480 * valor / maximo
		barras += fmt.Sprintf(
			`<text x="36" y="%d" fill="#d9fbf5" font-size="16">%s</text>`+
				`<rect x="36" y="%d" width="480" height="18" rx="9" fill="#0c2b2e"/>`+
				`<rect x="36" y="%d" width="%d" height="18" rx="9" fill="%s"/>`+
				`<text x="%d" y="%d" fill="#f0fdfa" font-size="16" font-weight="bold">%d min</text>`,
			y+16, o.rotulo, y+24, y+24, largura, o.cor, 48+largura, y+39, valor)
	}
	return fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="380" viewBox="0 0 760 380" font-family="DejaVu Sans, sans-serif">`+
			`<rect width="760" height="380" rx="24" fill="#06181a"/>`+
			`<text x="36" y="48" fill="#f0fdfa" font-size="24" font-weight="bold">ARA 164 — Gestão do Tempo (demo)</text>`+
			`<text x="36" y="74" fill="#7fa8a3" font-size="14">Minutos por quadrante de Eisenhower · %d%% do tempo no importante · 2026-12-16</text>`+
			`%s</svg>`+"\n",
		plano.PercentualImportante, barras)
}

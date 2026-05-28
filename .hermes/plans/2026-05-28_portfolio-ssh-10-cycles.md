# portfolio-ssh — 10 Ciclos de Melhoria "Wow Effect"

> **Meta:** Transformar o portfólio SSH numa experiência terminal inesquecível.
> Cada ciclo foca em algo que causa impacto visual e "wow" em quem conecta.

---

## Ciclo 1 — Big ASCII Logo + Boot Épico

**Arquivos:** `boot.go`
- Arte ASCII grande do nome "VITOR" com scanlines e cores degradê
- Boot com mais etapas visuais (LOADING KERNEL → NETWORK → STACK → AI CORE → AGENT READY)
- Barra de progresso com caracteres animados (▰▰▰▰▰▰▰▰▰▰)

## Ciclo 2 — Matrix Rain Background

**Arquivos:** `model.go`, `boot.go`, novo `rain.go`
- Colunas de caracteres katakana/verde caindo ao fundo durante boot e menu
- Controlado por timers independentes, sem travar a UI
- Efeito sutil (opacidade dim) pra não atrapalhar conteúdo

## Ciclo 3 — Glitch Multinível Aprimorado

**Arquivos:** `glitch.go`, `styles.go`
- 3 fases de glitch: (1) scramble rápido, (2) cores piscando, (3) revelação com brilho
- Caracteres glitch em verde matriz + ciano + amarelo alternando
- Som de "decodificação" visual mais densa e longa

## Ciclo 4 — Animações de Transição

**Arquivos:** `model.go`, `sections.go`
- Ao navegar entre seções: painel direito "desliza" ou faz fade
- Indicador de loading "scanning..." breve antes de mostrar conteúdo
- Cursor animado pulsando mais suave

## Ciclo 5 — Painéis de Conteúdo Enriquecidos

**Arquivos:** `sections.go`, `styles.go`
- Skills com barras de progresso animadas (já tem, mas animar o fill)
- Projetos em formato de "card" com bordas
- Experiência em formato de timeline visual
- Badges mais coloridos por categoria

## Ciclo 6 — Status Bar + Sistema de "Daemon"

**Arquivos:** `model.go`, `styles.go`, novo `status.go`
- Barra inferior com: carga CPU fictícia, conexão, uptime, pacotes enviados
- Simulação de "daemon monitoring" rodando
- Indicador de heartbeat piscando

## Ciclo 7 — Comandos Secretos / Easter Eggs

**Arquivos:** `model.go`
- `matrix` — ativa modo Matrix rain full screen
- `hack` — terminal entra em modo "hacking" com textos verdes rolando
- `panic` — simula kernel panic fake com mensagens dramáticas
- `cls` ou `clear` — limpa e mostra ASCII art surpresa
- Data de aniversário — mensagem especial

## Ciclo 8 — Suporte a Mouse

**Arquivos:** `model.go`
- Bubble Tea suporta mouse nativamente — clicar nas seções do menu
- Scroll com wheel no conteúdo
- Configurar `tea.WithMouseAllMotion()`

## Ciclo 9 — Temas de Cor Dinâmicos

**Arquivos:** `styles.go`, `model.go`
- Alternar entre temas com `t`:
  - Matrix (verde) — default
  - Hacker (amber/laranja) — estilo fallover
  - Cyberpunk (rosa/ciano)
  - Monochrome (branco/cinza)
- Persistir tema escolhido na sessão

## Ciclo 10 — Polimento Final + README

**Arquivos:** `README.md`, todos os arquivos
- Revisar código, garantir que nada quebrou
- Atualizar README com todos os comandos secretos
- Testar build final
- Garantir transições suaves entre todos os estados
- Adicionar hint de "comandos secretos" sutil no footer

---

## Verificação Final

```bash
cd /home/vitor/Documents/Desenvolvimento/portfolio-ssh
go build -o portfolio-ssh . && echo "BUILD OK"
```
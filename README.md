# portfolio-ssh

Terminal interativo do portfólio via SSH — uma experiência _TUI_ completa que roda direto no terminal, com animações Matrix, boot épico e navegação interativa.

```
ssh -p 2222 163.176.214.184
```

---

## Experiência

1. **Boot épico** — Logo ASCII "VITOR" com gradiente animado, 6 estágios modulares (KERNEL → STACK → CLOUD → AGENTIC → READY), barra de progresso ao vivo e dica `[any key to skip]`.
2. **Matrix Rain** — Chuva de caracteres katakana e alfanuméricos em tempo real no fundo do terminal como overlay.
3. **Glitch multi-estágio** — Ao abrir uma seção, cada linha passa por 3 fases: **Scramble** (embaralhamento) → **Flash** (explosão de cores) → **Reveal** (revelação gradual).
4. **Transições com scanning** — Efeito de "conexão/daemon" com pontos animados (`·` → `··` → `···` → `····`) antes do glitch.
5. **Menu interativo** — 5 seções colapsadas com conteúdo rico (skills, projetos, experiência, educação).
6. **Status bar** — CPU, memória, heartbeat animado, processos e tráfego de rede simulados — adaptável a terminais estreitos.
7. **Suporte a mouse** — Clique esquerdo nas seções do menu para navegar diretamente.
8. **Cores enriquecidas** — Destaques em amarelo (`lvlHigh`) para skills top, nome, empresas e diplomas.

### Navegação

| Tecla         | Ação                |
|---------------|---------------------|
| `↑` / `k`     | Seção anterior      |
| `↓` / `j`     | Próxima seção       |
| `Enter` / `→` | Abrir seção         |
| `q` / `Ctrl+C`| Desconectar         |

Durante o boot, qualquer tecla (exceto `q`) pula a animação e vai direto ao menu.

---

## Stack

- **[wish](https://github.com/charmbracelet/wish)** — servidor SSH
- **[bubbletea](https://github.com/charmbracelet/bubbletea)** — framework TUI (model-view-update)
- **[lipgloss](https://github.com/charmbracelet/lipgloss)** — estilos CSS-like no terminal

---

## Rodar localmente

```bash
go mod tidy

mkdir -p .ssh
ssh-keygen -t ed25519 -f .ssh/portfolio_ed25519 -N ""

go build -o portfolio-ssh .
./portfolio-ssh

# Em outro terminal:
ssh -p 2222 -o StrictHostKeyChecking=no localhost
```

---

## Deploy com systemd

Use o arquivo `portfoliossh.service` na raiz do projeto como base:

```bash
sudo cp portfoliossh.service /etc/systemd/system/portfoliossh.service
sudo systemctl daemon-reload
sudo systemctl enable portfoliossh
sudo systemctl start portfoliossh
sudo systemctl status portfoliossh
```

### Logs

```bash
journalctl -u portfoliossh -f
```

---

## Estrutura do projeto

```
portfolio-ssh/
├── main.go       # servidor wish + handler SSH
├── model.go      # root model (boot → menu), handlers, rendering
├── boot.go       # animação de boot com logo ASCII
├── rain.go       # Matrix rain background (katakana + alfanumérico)
├── glitch.go     # decoder multi-estágio (scramble → flash → reveal)
├── status.go     # status bar com CPU/memória/heartbeat
├── sections.go   # conteúdo de cada seção (identity, stack, etc.)
├── styles.go     # palette de cores + estilos lipgloss
└── portfoliossh.service  # unit do systemd
```
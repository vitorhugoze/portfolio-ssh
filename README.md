# portfolio-ssh

Terminal interativo do portfólio via SSH.  
Stack: [wish](https://github.com/charmbracelet/wish) · [bubbletea](https://github.com/charmbracelet/bubbletea) · [lipgloss](https://github.com/charmbracelet/lipgloss)

```
ssh vitor@vitorhugo.dev
```

---

## Experiência

1. **Boot sequence** — barra de progresso animada com steps (KERNEL / STACK / CLOUD / AGENTIC_AI)
2. **Menu interativo** — 5 seções colapsadas, navegação com `↑↓` e `Enter`
3. **Efeito Matrix** — ao expandir, cada linha decodifica caractere por caractere (estilo glitch → texto real)

## Rodar localmente

```bash
go mod tidy

mkdir -p .ssh
ssh-keygen -t ed25519 -f .ssh/portfolio_ed25519 -N ""

go build -o portfolio-ssh .
./portfolio-ssh

# outro terminal:
ssh -p 2222 -o StrictHostKeyChecking=no localhost
```

## Deploy com systemd

Use o arquivo `portfoliossh.service` na raiz do projeto como base.
Copie-o para `/etc/systemd/system/portfoliossh.service` e ajuste o caminho do binário se necessário.

```bash
sudo cp portfoliossh.service /etc/systemd/system/portfoliossh.service
sudo systemctl daemon-reload
sudo systemctl enable portfoliossh
sudo systemctl start portfoliossh
sudo systemctl status portfoliossh
```

Para logs:

```bash
journalctl -u portfoliossh -f
```

## Estrutura

```
portfolio-ssh/
├── main.go      # servidor wish + handler
├── model.go     # root model (boot → menu)
├── boot.go      # animação de boot
├── glitch.go    # decoder Matrix por linha
├── sections.go  # conteúdo de cada seção
├── styles.go    # palette + lipgloss styles
└── Dockerfile
```
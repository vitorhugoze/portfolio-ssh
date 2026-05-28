package main

import (
	"fmt"
	"strings"
)

// ── Section IDs ───────────────────────────────────────────────────────────────

type sectionID int

const (
	secIdentity sectionID = iota
	secStack
	secProjects
	secExperience
	secEducation
	numSections
)

// ── LogLine — a line with a log level tag ─────────────────────────────────────

type logLevel string

const (
	lvlInfo  logLevel = "INFO"
	lvlData  logLevel = "DATA"
	lvlWarn  logLevel = "WARN"
	lvlSys   logLevel = "SYS "
	lvlHigh  logLevel = "HIGH"
	lvlBlank logLevel = "    "
)

type logLine struct {
	level   logLevel
	content string
}

func ll(lv logLevel, content string) logLine { return logLine{lv, content} }
func lb() logLine                            { return logLine{lvlBlank, ""} }

// ── Section metadata ──────────────────────────────────────────────────────────

type sectionDef struct {
	id       sectionID
	tag      string
	label    string
	hint     string
	daemon   string // daemon name shown in log prefix
	logLines func() []logLine
	lines    func() []string // kept for glitch block (plain strings)
}

func allSections() []sectionDef {
	defs := []sectionDef{
		{
			id:       secIdentity,
			tag:      "01",
			label:    "IDENTITY",
			hint:     "name · role · location · contact",
			daemon:   "identity.service",
			logLines: identityLogLines,
		},
		{
			id:       secStack,
			tag:      "02",
			label:    "CORE STACK",
			hint:     "languages · frameworks · tooling",
			daemon:   "stack.service",
			logLines: stackLogLines,
		},
		{
			id:       secProjects,
			tag:      "03",
			label:    "PROJECTS",
			hint:     "5 projects · saas · oss · agentic ai",
			daemon:   "projects.service",
			logLines: projectLogLines,
		},
		{
			id:       secExperience,
			tag:      "04",
			label:    "EXPERIENCE",
			hint:     "esquemátika · t-systems",
			daemon:   "experience.service",
			logLines: experienceLogLines,
		},
		{
			id:       secEducation,
			tag:      "05",
			label:    "EDUCATION & CERTS",
			hint:     "mba usp · google · linkedin",
			daemon:   "education.service",
			logLines: educationLogLines,
		},
	}
	// auto-generate plain lines() from logLines for glitch block
	for i := range defs {
		d := &defs[i]
		d.lines = func(dd *sectionDef) func() []string {
			return func() []string {
				lls := dd.logLines()
				out := make([]string, len(lls))
				for j, l := range lls {
					out[j] = renderLogLineStr(l)
				}
				return out
			}
		}(d)
	}
	return defs
}

// renderLogLineStr renders a logLine to a plain string (no ANSI), used by glitch block.
func renderLogLineStr(l logLine) string {
	if l.level == lvlBlank {
		return ""
	}
	return fmt.Sprintf("[%s]  %s", l.level, l.content)
}

// ── Content builders ─────────────────────────────────────────────────────────

func identityLogLines() []logLine {
	kv := func(k, v string) string {
		return fmt.Sprintf("%-10s  %s", k, v)
	}
	return []logLine{
		lb(),
		ll(lvlSys, "process started — loading identity module"),
		lb(),
		ll(lvlHigh, kv("NAME", "VITOR HUGO ZEFERINO")),
		ll(lvlData, kv("ROLE", "SOFTWARE ENGINEER")),
		ll(lvlInfo, kv("LOC", "BLUMENAU, BR")),
		ll(lvlData, kv("MAIL", "VITORHUGOZEFERINO@HOTMAIL.COM")),
		ll(lvlData, kv("CELL", "+55 47 992474906")),
		ll(lvlData, kv("WEB", "VITORHUGOZE.GITHUB.IO")),
		ll(lvlData, kv("GITHUB", "GITHUB.COM/VITORHUGOZE")),
		lb(),
		ll(lvlSys, "identity module loaded — 7 fields OK"),
	}
}

func stackLogLines() []logLine {
	type skill struct {
		name  string
		level int
	}
	skills := []skill{
		{"JAVA / GOLANG  ", 10},
		{"SPRING BOOT    ", 10},
		{"AGENTIC AI     ", 8},
		{"CLOUD (AWS/OCI)", 8},
		{"DEVOPS / CI-CD ", 7},
		{"REACT          ", 6},
		{"SQL SERVER     ", 7},
		{"DOCKER         ", 8},
	}

	out := []logLine{
		lb(),
		ll(lvlSys, "enumerating installed capabilities..."),
		lb(),
	}
	for i, s := range skills {
		bar := strings.Repeat("█", s.level) + strings.Repeat("░", 10-s.level)
		lv := lvlInfo
		if s.level >= 10 {
			lv = lvlHigh
		} else if s.level >= 9 {
			lv = lvlData
		} else if s.level <= 6 {
			lv = lvlWarn
		}
		out = append(out, ll(lv,
			fmt.Sprintf("[%02d] %-18s %s  %d/10", i+1, s.name, bar, s.level),
		))
	}
	out = append(out, lb(), ll(lvlSys, "8 capabilities registered"))
	return out
}

func projectLogLines() []logLine {
	type proj struct {
		name string
		tag  string
		desc string
		tech string
		url  string
	}
	projects := []proj{
		{
			name: "WAME API",
			tag:  "SAAS_LIVE",
			desc: "SaaS de automação de mensageria via WhatsApp.",
			tech: "Go · Oracle Cloud · Stripe · Jenkins",
			url:  "wameapi.com",
		},
		{
			name: "BITCOIN API",
			tag:  "REST_API",
			desc: "API REST histórica de preços de Bitcoin com CI/CD completo.",
			tech: "Java · Spring Boot · Docker · Oracle Cloud",
			url:  "github.com/vitorhugoze/bitcoin-api",
		},
		{
			name: "DATA VAULT",
			tag:  "OPEN_SOURCE",
			desc: "Skill OpenClaw para persistência colunar em agentes de IA.",
			tech: "OpenClaw · ClawHub",
			url:  "github.com/vitorhugoze/lance-store",
		},
		{
			name: "EMAIL MONITOR AGENT",
			tag:  "AGENTIC_AI",
			desc: "Agente autônomo que resume e-mails e envia via WhatsApp.",
			tech: "Hermes Agent · Go",
			url:  "github.com/vitorhugoze/agente-resumo-emails",
		},
		{
			name: "CRONOS BACKUP",
			tag:  "CLI_TOOL",
			desc: "CLI + serviço Go para backups agendados com limpeza automática.",
			tech: "Go",
			url:  "github.com/vitorhugoze/cronos",
		},
	}

	out := []logLine{
		lb(),
		ll(lvlSys, fmt.Sprintf("scanning project registry — %d entries found", len(projects))),
		lb(),
	}
	for i, p := range projects {
		lv := lvlInfo
		if p.tag == "SAAS_LIVE" || p.tag == "AGENTIC_AI" {
			lv = lvlData
		}
		out = append(out,
			ll(lvlSys, fmt.Sprintf("── [%d/%d] %s  [%s]", i+1, len(projects), p.name, p.tag)),
			ll(lv, "desc  "+p.desc),
			ll(lvlInfo, "tech  "+p.tech),
			ll(lvlData, "url   "+p.url),
			lb(),
		)
	}
	return out
}

func experienceLogLines() []logLine {
	return []logLine{
		lb(),
		ll(lvlSys, "loading work history..."),
		lb(),
		ll(lvlHigh, "ESQUEMÁTIKA                           2022.08 – PRESENT"),
		ll(lvlInfo, "Software Engineer · Full-time · Blumenau, BR"),
		lb(),
		ll(lvlInfo, "· Agente de IA multietapas para Business Intelligence"),
		ll(lvlInfo, "  transformando dados brutos em insights via OpenClaw."),
		ll(lvlInfo, "· Assistente RAG para suporte técnico interno com"),
		ll(lvlInfo, "  consulta à base de conhecimento proprietária."),
		ll(lvlInfo, "· Automação de lançamento de notas fiscais via"),
		ll(lvlWarn, "  PlugStorage — redução de 50%+ na carga operacional."),
		ll(lvlInfo, "· Envio em lote de cobranças via WhatsApp (WAHA API)."),
		lb(),
		ll(lvlSys, "────────────────────────────────────────────────────"),
		lb(),
		ll(lvlHigh, "T-SYSTEMS                              9 MONTHS"),
		ll(lvlInfo, "Specialized ERP Technical Support"),
		lb(),
		ll(lvlInfo, "· Diagnóstico de sistemas ERP embarcados em plantas"),
		ll(lvlInfo, "  automotivas via análise de logs de sistema."),
		lb(),
		ll(lvlSys, "2 entries loaded — uptime nominal"),
	}
}

func educationLogLines() []logLine {
	return []logLine{
		lb(),
		ll(lvlSys, "mounting education filesystem..."),
		lb(),
		ll(lvlData, "── ACADEMIC ──────────────────────────────────────"),
		lb(),
		ll(lvlHigh, "MBA EM ENGENHARIA DE SOFTWARE — USP"),
		ll(lvlWarn, "2024.10 — 2027.04 · status: IN_PROGRESS"),
		lb(),
		ll(lvlHigh, "ANÁLISE E DESENVOLVIMENTO DE SISTEMAS — ESTÁCIO"),
		ll(lvlData, "2019.01 — 2022.06 · status: COMPLETED"),
		lb(),
		ll(lvlData, "── CERTIFICATIONS ────────────────────────────────"),
		lb(),
		ll(lvlInfo, "GOOGLE SKILLS"),
		ll(lvlData, "· Introduction to Generative AI     [2026.03]"),
		ll(lvlData, "· Transformer Models and BERT Model [2026.03]"),
		lb(),
		ll(lvlInfo, "LINKEDIN LEARNING"),
		ll(lvlInfo, "· Integrando IA Generativa na Estratégia de Negócios [2026.05]"),
		ll(lvlInfo, "· Técnicas Avançadas de Java [2026.05]"),
		lb(),
		ll(lvlSys, "education module OK — 2 degrees · 4 certs"),
	}
}

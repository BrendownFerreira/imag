# docs/ — mapa da documentação

Documentação **interna** do projeto `imag` (produto + engenharia + backlog).  
Para **usar a ferramenta**, o ponto de entrada público é o [`README.md`](../README.md) na raiz.

---

## Realidade atual do projeto (ler primeiro)

| Fato | Implicação na doc |
|---|---|
| CLI Go monocomando, autor solo | Docs curtas; sem processo de time corporativo |
| Código quase todo em `cmd/imag/` | SDD descreve monólito real, não arquitetura futura inventada |
| Uso humano **e** por agentes de IA | README = humanos; `AGENTS.md` = como a IA opera |
| Windows é o ambiente principal do autor | Exemplos de build com `imag.exe` ok; paths estilo `D:\bin` |
| `AGENTS.md` e `.agents/` **não sobem** no git (ignore atual) | Contrato de agente é local; não dependa dele em clones limpos |
| `docs/**` pode ir pro remoto | PRD/SDD/backlog são a memória versionável do projeto |

---

## O que abrir em cada situação

| Você quer… | Abra |
|---|---|
| Instalar / converter / ver flags | [`README.md`](../README.md) |
| Saber o que o produto é / não é | [`prd/PRODUCT.md`](prd/PRODUCT.md) |
| Entender código, pipeline, decisões | [`sdd/ARCHITECTURE.md`](sdd/ARCHITECTURE.md) |
| Ver o que falta fazer | [`backlog/READY.md`](backlog/READY.md) |
| Ver o que já foi entregue | [`backlog/DONE.md`](backlog/DONE.md) |
| **Publicar release / tag** | [`RELEASE.md`](RELEASE.md) |
| **Skill para agentes** | [`../skills/README.md`](../skills/README.md) · [`../skills/imag/SKILL.md`](../skills/imag/SKILL.md) |
| Rodar `imag` via agente (sessão local) | skill instalada ou `AGENTS.md` local |
| Implementar feature no repo | READY → SDD → código → DONE + README se for público |

### Regra de 10 segundos

- **O quê / para quem / não faz** → PRD  
- **Como o binário funciona por dentro** → SDD  
- **Lista de tarefas** → READY / DONE  
- **Comando exato + JSON + exit code** → AGENTS (ou README)

---

## Estrutura

```
docs/
├── README.md              ← você está aqui
├── prd/
│   └── PRODUCT.md         ← PRD (Product Requirements)
├── sdd/
│   └── ARCHITECTURE.md    ← SDD (Software Design)
├── backlog/
│   ├── READY.md           ← a fazer
│   └── DONE.md            ← feito
└── RELEASE.md             ← como publicar tag + GitHub Release
```

| Artefato | Nome comum | Não confundir com |
|---|---|---|
| PRD | Requisitos de **produto** | Lista de bugs ou design de código |
| SDD | Design **técnico** | Marketing do README |
| READY | Backlog priorizado | Issues do GitHub (ainda não usamos como fonte única) |
| DONE | Histórico enxuto | Changelog de release (GitHub Releases) |
| AGENTS.md | Contrato **operacional** para IA | Doc de produto para usuários |

Isso é **docs-as-code** clássico (PRD + design + backlog), não um framework proprietário.

---

## Manutenção (só o essencial)

1. Ideia nova → uma linha em `backlog/READY.md`  
2. Entregou → move para `DONE.md`; se o usuário final vê a feature, atualiza o **README**  
3. Mudou escopo do produto → `prd/PRODUCT.md`  
4. Mudou pipeline/arquivos/decisão técnica relevante → `sdd/ARCHITECTURE.md`  
5. Mudou flags, JSON ou exit codes → **README** + **AGENTS.md** no mesmo PR/commit mental  

**Não** duplique a tabela de flags em três lugares longos: README é a fonte humana; AGENTS repete só o contrato de automação.

---

## O que não recriar

- `Features_Ideas.md` na raiz → substituído por READY/DONE  
- `docs/AI.md` → substituído por `AGENTS.md` na raiz  

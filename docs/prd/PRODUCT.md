# PRD — imag

| | |
|---|---|
| Tipo | Product Requirements Document |
| Status | Ativo — reflete o produto **como está hoje** + direção |
| Público deste doc | Autor e quem for contribuir |
| Não é | Manual de uso (isso é o README) |

---

## 1. Em uma frase

`imag` é uma CLI local em Go que converte lotes de imagens para **WebP/AVIF** (SEO) e também exporta **PNG/JPEG**, com defaults de web, boa para script/CI e para **agentes de IA** economizarem tokens (sem vision).

---

## 2. Por que existe

- Ferramentas de imagem costumam ser GUI, SaaS ou scripts frágeis.  
- Em projetos web, o fluxo real é: pasta de assets → formatos modernos → deploy.  
- Em sessões com IA, abrir PNG/JPG no modelo é caro; um binário com **`-json`** devolve paths e bytes.

---

## 3. Quem usa (realidade atual)

| Persona | Como usa o imag |
|---|---|
| **Autor (dev web)** | `imag` no PATH; otimiza `assets`/`public`/`products` |
| **Agente de IA (sessão local)** | Shell: `-json -quiet`; lê manifesto; atualiza `src`/`srcset` se preciso |
| **CI / script** (secundário) | Exit `0/1/2` + JSON; ainda sem action oficial de marketplace |

Não há time de produto separado. O “PM” e o “dev” são a mesma pessoa.

---

## 4. Estado do produto

### 4.1 Hoje (MVP útil e público)

- Batch recursivo + workers por CPU  
- Saídas: **WebP, AVIF** (SEO) e **PNG, JPEG/JPG** (export clássico)  
- Presets `seo` / `ecommerce` / `thumbnail`  
- Resize max-width/height sem upscale  
- `-format auto` (SEO), dry-run, filtros, ignore-dirs  
- PATH com autorização (`-install-path`)  
- Automação: `-json`, `-quiet`, exit codes, non-TTY sem prompt  

### 4.2 Parcial / honesto

| Tema | Situação |
|---|---|
| HEIC/HEIF | Extensão aceita; decode costuma **falhar** |
| GIF animado | Só o 1º frame |
| Ícones minúsculos | Saída pode **aumentar** de tamanho (`bytes_saved` negativo) |
| `info` / `list` | **Não existem** — só conversão + manifesto pós-run |

### 4.3 Explicitamente fora de escopo

GUI, cloud, CDN, editor criativo, legendas/vision, servidor HTTP.

---

## 5. Requisitos

### Entregues (não reabrir sem motivo)

| ID | Requisito |
|---|---|
| RF-01 | Entrada comum web → WebP/AVIF |
| RF-01b | Export forçado → PNG e JPEG/JPG |
| RF-02 | Batch + concorrência |
| RF-03 | `-format auto` |
| RF-04 | Resize proporcional |
| RF-05 | Presets seo/ecommerce/thumbnail |
| RF-06 | dry-run, verbose, include/exclude, ignore-dirs, overwrite |
| RF-07 | PATH check/install com autorização |
| RF-08 | Exit 0 / 1 / 2 |
| RF-09 | Manifesto `-json` (items + bytes) |
| RF-10 | Resumo humano de bytes |

### Próximos (detalhe em `backlog/READY.md`)

| ID | Requisito | Por quê agora |
|---|---|---|
| RF-11 | `info` / `list` sem converter | Maior ganho para agentes (metadados baratos) |
| RF-15 | only-if-smaller | Evita “otimizar” para pior |
| RF-16 | HEIC real **ou** tirar da lista de suporte | Honestidade de produto |
| RF-12 | `imag.json` | Projetos repetitivos / CI |
| RF-13 | Strip metadados | Peso + privacidade |
| RF-14 | Scoop/brew/winget | Distribuição |

---

## 6. Princípios de produto (decisões estáveis)

1. **Uma coisa bem feita** — converter/otimizar para web, não ser Photoshop.  
2. **Automação first-class** — JSON e exit codes não são afterthought.  
3. **Sem surpresa no PATH** — mudar ambiente do usuário exige `y` ou `-yes`.  
4. **Defaults opinativos, override fácil** — preset + flags manuais ganham.  
5. **README em inglês** (audiência GitHub); docs internas podem ser em PT.

---

## 7. Sucesso

- Um comando deixa uma pasta de assets “web-ready”.  
- Um agente termina o fluxo sem vision e sem inventar flags.  
- Falha parcial não parece sucesso (exit 2 / `ok: false`).

---

## 8. Onde está o resto

| Precisa de | Arquivo |
|---|---|
| Flags e install | [`README.md`](../../README.md) |
| Código / pipeline | [`sdd/ARCHITECTURE.md`](../sdd/ARCHITECTURE.md) |
| Tarefas | [`backlog/READY.md`](../backlog/READY.md) · [`DONE.md`](../backlog/DONE.md) |
| Operação por IA | `AGENTS.md` (raiz, local) |

# ai-humanizer

![Python 3.9+](https://img.shields.io/badge/python-3.9%2B-3776AB?logo=python&logoColor=white)
![Quick rules: no dependencies](https://img.shields.io/badge/quick%20rules-no%20dependencies-5ee9a1)
![52 tests](https://img.shields.io/badge/tests-52%20passing-brightgreen)
![MIT](https://img.shields.io/badge/license-MIT-blue)

**A local humanizer for prose that reads like a model wrote it.**

Two engines in one editor:

- **Quick rules** — a deterministic string pipeline with no model, no network and
  about 3 MB of RAM over a bare Python. Fast, auditable, and it cannot invent a
  fact.
- **Local model** — optional inference through [Ollama](https://ollama.com) on
  one of the open Hugging Face Humanizer models. Heavier, slower, and better at
  restructuring sentences, but it runs on your machine and you review the output.

![ai-humanizer's rewrite view: the editor, the clean result, change chips and the Clean/Diff tabs](assets/ui-rewrite.png)

> Detection is deliberately **not** part of this repo. A rewriter should not be
> graded by the logic it optimises, so scoring lives in a separate project:
> [topframe-detect](https://github.com/samckaplan/topframe-detect).

## Contents

- [At a glance](#at-a-glance)
- [Quick start](#quick-start)
- [The web UI](#the-web-ui)
- [Quick rules](#quick-rules)
- [Local models](#local-models)
- [Command line](#command-line)
- [Performance and memory](#performance-and-memory)
- [Architecture](#architecture)
- [HTTP and Python APIs](#http-and-python-apis)
- [Privacy and security](#privacy-and-security)
- [Limits and responsible use](#limits-and-responsible-use)
- [Development](#development)
- [Project layout](#project-layout)
- [FAQ](#faq)
- [Roadmap](#roadmap)
- [Related projects](#related-projects)
- [Contributors](#contributors)
- [License](#license)

## At a glance

| | Quick rules | Local model |
| --- | --- | --- |
| What it does | rewrites surface patterns with string rules | rewrites with a Humanizer LLM via Ollama |
| Install | nothing; Python 3.9+ | Ollama plus a 2.5–7.6 GB pull |
| Memory | ~3 MB over a bare Python | the model's own footprint |
| Speed | 2–15 ms for an article | seconds per passage, hardware dependent |
| Determinism | yes, seeded | no; sampling |
| Network | none | loopback to Ollama only |
| Can invent content | no | possible — review numbers, names and quotes |
| Best for | clichés, rhythm, dashes, contractions | restructuring stiff paragraphs |

The rest of the project — segmentation, the UI, the HTTP API, the CLI — is
shared.

## Quick start

Quick rules need nothing but Python 3.9 or newer:

```sh
git clone https://github.com/samckaplan/ai-humanizer
cd ai-humanizer
./bin/ai-humanizer --version
./bin/ai-humanizer serve          # web UI on http://127.0.0.1:8765
```

Or install the console command into a venv:

```sh
python3 -m venv ~/.venvs/ai-humanizer
~/.venvs/ai-humanizer/bin/pip install .
~/.venvs/ai-humanizer/bin/ai-humanizer humanize draft.txt
```

On macOS there is a double-clickable app that starts the local server and opens
the UI:

```sh
./packaging/macos/install-app.sh     # installs /Applications/AI Humanizer.app
```

To use the model engine, install Ollama and pull a model — see
[Local models](#local-models).

## The web UI

```sh
./bin/ai-humanizer serve
```

One page, two panes. Paste a draft, choose **Quick rules** or **Local model**,
pick a strength, and hit **Humanize**. The right pane shows the clean rewrite and
a word-level diff, with chips counting what each pass changed. Copy, download, or
push the result back into the editor.

![the Diff tab: word-level additions and deletions](assets/ui-diff.png)

- No framework, no bundler, no web fonts, no CDN. Static files and two JSON
  endpoints.
- Binds to `127.0.0.1` by default.
- Quick rules are keyboard-first: `⌘↵` on macOS, `ctrl↵` elsewhere.
- Deep link for demos: `http://127.0.0.1:8765/?demo=rewrite`, add `&tab=diff`
  to open on the diff.

## Quick rules

A fixed pipeline of string passes, applied in order. No sampling, no
temperature, no ranking of candidates.

### What it does to a paragraph

Before:

> In today's fast-paced world, artificial intelligence has become a pivotal force
> in reshaping how organizations approach content creation. Furthermore, the
> integration of these systems into everyday workflows — from drafting emails to
> summarizing reports — has unlocked unprecedented levels of efficiency.
> Moreover, it is important to note that a comprehensive understanding of these
> tools is essential for fostering collaboration and driving innovation across
> teams.

After (`--level strong`):

> Artificial intelligence has become a key force in reshaping how companies
> approach writing. And the integration of these systems into everyday workflows
> (from drafting emails to summarizing reports) has unlocked huge levels of
> efficiency. Plus, note that a full picture of these tools is key to building
> collaboration and pushing new ideas across teams.

The rewrite reports what fired: `1 contractions`, `27 phrasings`, `2 dashes`,
`1 asides`. Nothing was added and no claim changed. Rerun the same input and you
get the same bytes.

### The passes

| # | Pass | Rules | Example |
| ---: | --- | ---: | --- |
| 1 | Contractions | 49 | `it is → it's`, `do not → don't`, `would have → would've` |
| 2 | Plain words | 211 | `delve into → dig into`, `leverage → use`, `serves as → is` |
| 3 | Clichés | 65 | `Furthermore, → And`, `In conclusion, → So,`, `It is important to note that → Note that` |
| 4 | Transitions and openers | 26 + 7 | `Moreover, → Plus,`, `Additionally, → Also,` |
| 5 | Tightening | 21 verbs + 14 intensifiers | drops optional `that`; trims `significantly`, `highly`, `truly` |
| 6 | Dash handling | — | a short aside becomes a parenthetical; a dash before a clause becomes a semicolon |
| 7 | Sentence surgery | medium/strong | splits long compounds at `, and`, `, so`, `; ` and participial tails |
| 8 | Joins and openers | strong | folds two very short pronoun sentences into one; adds a few discourse markers |

Design rules that keep it from mangling text:

- Comma-suffixed clichés only fire at the start of a sentence, so a rule cannot
  reach into the middle of a clause.
- Splits are refused when either half would not be a clause, which protects
  lists and compound subjects. `The spices of Asia, the dishes of Italy, and the
  stews of Europe all reflect local history` survives intact.
- Contractions skip relative clauses: `That is what makes us who we are` does not
  become `who we're`.
- Intensifiers are never deleted right after an article, so `a highly effective
  plan` stays grammatical.
- Optional-`that` deletion is limited to a known list of reporting verbs.

Every change is counted and returned under a small set of keys: `contractions`,
`cliches`, `tightened`, `intensifiers`, `em_dashes`, `parentheticals`, `splits`,
`merges`, `openers`, `paragraph_breaks`.

The reasoning and sources behind each rule are in
[docs/HOW-HUMANS-WRITE.md](docs/HOW-HUMANS-WRITE.md).

### Rewrite levels

| Level | Passes | Use when |
| --- | --- | --- |
| `light` | 1–6 | you like the draft and only want the obvious tells gone |
| `medium` | 1–7, default | normal cleanup; long sentences get split |
| `strong` | 1–8 | heavy surgery: splits, joins and a few added discourse markers |

`strong` will occasionally produce a sentence you want to re-edit by hand. That
is the correct trade for a rule engine: you can always see what it did.

## Local models

Model mode is optional and entirely local. The app talks to an Ollama server on
`127.0.0.1:11434`, refuses to list models unless Ollama reports cloud features
disabled, and never sends a draft anywhere else.

1. Install [Ollama](https://ollama.com/download).
2. Disable cloud features:
   [local-only mode](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features),
   then restart. For a terminal-started server, use
   `OLLAMA_NO_CLOUD=1 ollama serve`.
3. Pull one model from the table. The pull downloads weights; rewrites run on
   your machine.
4. In the editor, choose **Local model**. Supported installed models appear
   automatically; **Refresh** rescans after a new pull. From the CLI, use
   `ai-humanizer models` and `ai-humanizer humanize draft.txt --model NAME`.

| Model | Download | Install |
| --- | ---: | --- |
| [Open Humanizer 4B](https://huggingface.co/akhaliq/open-humanizer-4b) (Q4_K_M) | ~2.5 GB | `ollama pull hf.co/akhaliq/open-humanizer-4b:Q4_K_M` |
| [GoHumanize 4B](https://huggingface.co/gohumanize/gohumanize-open-humanizer) (Q4_K_M) | ~2.5 GB | `ollama pull hf.co/gohumanize/gohumanize-open-humanizer:Q4_K_M` |
| [Original Humanizer 12B](https://huggingface.co/jialinyyzz/humanizer) (Q4_K_M) | ~7.6 GB | `ollama pull hf.co/jialinyyzz/humanizer:Q4_K_M` |

For an existing Feather GGUF, put `FROM ./humanizer-12b-Q8_0.gguf` (or the path
to another 12B quantization) in a `Modelfile`, run
`ollama create feather-humanizer:12b -f Modelfile`, then select
**Humanizer 12B · Feather**. That profile uses the original completion prompt
and sampling settings. See [NOTICE.feather](NOTICE.feather) for attribution.

Constraints worth knowing before you rely on it:

- Model mode accepts drafts up to 6 KB (UTF-8). Quick rules handle longer ones.
- The result is flagged when numbers, URLs, email addresses or quotations changed.
  Review model output for changes in meaning.
- The 4B options are English-focused. GoHumanize recommends short passages and
  reports occasional dropped numbers in its own evaluation.
- A different local port can be set with `AI_HUMANIZER_OLLAMA_PORT`.

The compact picks use publisher-provided GGUF files. On 11 December 2026,
Hugging Face showed about 4,600 monthly downloads for Open Humanizer and 8,600
for GoHumanize. Download counts measure usage; the publishers report results on
different test sets.

### Free-tier provider config

`ai-humanizer providers` prints preconfigured endpoints for the publishers' free
Hugging Face demos, [Open Humanizer 4B](https://huggingface.co/spaces/akhaliq/open-humanizer-4b-demo)
and [Humanizer 12B](https://huggingface.co/spaces/jialinyyzz/humanizer). The
command detects `HF_TOKEN` without reading account data or printing credentials.
Demo availability and quotas depend on Hugging Face. Rewrites in this app stay
local even when a cloud token is present; the provider list is configuration
information, not a network client.

## Command line

```sh
ai-humanizer humanize draft.txt                 # quick rules, to stdout
ai-humanizer humanize draft.txt --level light   # lighter touch
ai-humanizer humanize draft.txt --level strong  # more surgery
ai-humanizer humanize draft.txt --model NAME    # local model instead
ai-humanizer humanize draft.txt -o clean.txt    # write to a file
ai-humanizer humanize draft.txt --json          # rewrite + change counts
cat draft.txt | ai-humanizer humanize - -q      # stdin, quiet
ai-humanizer models                             # supported installed models
ai-humanizer providers                          # free-tier config, no requests
ai-humanizer bench                              # timing and peak RSS
ai-humanizer serve                              # local web UI
```

`humanize --json` returns:

```json
{
  "text": "Artificial intelligence has become a key force ...",
  "changes": { "cliches": 27, "contractions": 1, "em_dashes": 2, "parentheticals": 1 },
  "level": "strong"
}
```

In model mode the payload also carries the model name and any `warnings` about
changed numbers, URLs, emails or quotations.

Exit codes: `0` success, `2` unreadable file, bad arguments or an actionable
Ollama error (not running, cloud enabled, model missing, draft over 6 KB), and
`130` interrupted. The HTTP API returns `503` for the same model errors.

## Performance and memory

Quick rules. Peak RSS is the whole process, interpreter included. Measured on a
2020 MacBook Air, Python 3.15.3, one fresh process per row; a bare interpreter is
13.5 MB, so the pipeline adds about 3 MB. On Python 3.9 the same table is roughly
3 MB lower across the board.

| Input | Words | Rewrite time | Peak RSS |
| --- | ---: | ---: | ---: |
| 1.2 KB | 155 | 2.0 ms | 16.6 MB |
| 9.3 KB | 1,240 | 14.2 ms | 16.8 MB |
| 69.5 KB | 9,300 | 105 ms | 17.0 MB |
| 695 KB | 93,000 | 1.04 s | 20.6 MB |

Reproduce with `python3 bench/measure.py`; it runs each size in a fresh
interpreter because peak RSS never goes back down inside a process.

Model mode is measured in seconds rather than milliseconds and depends on the
model size and the machine. The 4B Q4 models fit comfortably on 16 GB of unified
memory; the 12B Q4 wants more headroom. Ollama keeps the model loaded between
requests, so the second rewrite is faster than the first.

## Architecture

```
browser ──HTTP──▶ server.py ──┬─▶ humanize.py ──▶ text.py
                              │        │
                              │   lexicons.py
                              └─▶ local_models.py ──▶ Ollama (127.0.0.1:11434)
                       static files in ui/
```

| Module | Responsibility |
| --- | --- |
| `text.py` | segmentation into paragraphs and sentences, tokenising, contraction matching |
| `lexicons.py` | every list and rule, as plain data: clichés, replacements, verbs, intensifiers |
| `humanize.py` | the ordered rule passes, clause checks, change counters, seeding |
| `local_models.py` | Ollama discovery, model profiles, cloud-disabled check, inference, warnings |
| `providers.py` | free-tier provider configuration; never makes requests |
| `server.py` | `http.server` on loopback, static assets, JSON endpoints, a 4 MB body cap |
| `ui/` | `index.html`, `app.css`, `app.js` — vanilla, no build step |
| `cli.py` | `argparse` front end, JSON output, exit codes, bench |

About 3,200 lines including tests, UI and docs.

## HTTP and Python APIs

Start the server (`ai-humanizer serve`) and call the endpoints:

```
POST /api/humanize
{"text": "...", "level": "medium", "seed": 7}
{"text": "...", "level": "medium", "seed": 7, "model": "hf.co/akhaliq/open-humanizer-4b:Q4_K_M"}

200 {"text": "...", "changes": {"cliches": 12}, "level": "medium"}
400 {"error": "level must be one of: light, medium, strong"}
503 {"error": "Ollama is not running on 127.0.0.1:11434."}

GET /api/health   -> {"version", "python", "rss_mb", "levels"}
GET /api/models   -> {"models": [{"id", "label", "fixed_settings"}]}
```

From Python:

```python
from ai_humanizer import humanize

result = humanize(text, level="medium", seed=7)
print(result["text"])
print(result["changes"])
```

`humanize` is pure: no I/O, no global state, no network. Byte-identical output
for a given input, level and seed. Model inference lives in `local_models` and is
only reached when you ask for it.

## Privacy and security

- No telemetry, no analytics, no accounts, no update check.
- Quick rules never touch the network. The UI server binds to `127.0.0.1` unless
  you explicitly pass `--host`.
- Model mode talks only to the configured local Ollama port, and only after the
  server confirms `cloud.disabled == true`.
- No cookies, no sessions, no third-party assets. Request bodies are capped at
  4 MB and must be JSON.
- Drafts are not written to disk except the files you ask for with `-o` or
  **Download**. The UI stores only your last model choice in `localStorage`.

## Limits and responsible use

- **Both engines change style, not substance.** Specifics, evidence and structure
  are content. A text with five parallel paragraphs and no concrete detail will
  still read like that after a rewrite.
- **This is not a detector and not a bypass.** Whether any particular detector's
  verdict changes is outside its control; a low detector score is weak evidence
  about authorship in either direction. The literature on why is reviewed in
  [topframe-detect/docs](https://github.com/samckaplan/topframe-detect/blob/main/docs/DETECTION-RESEARCH.md).
- **Model output can drift in meaning.** The app flags changed numbers, URLs,
  emails and quotations, but you are the check.
- **Rule-based edits can be stiff.** Read the output. The rulebook is small
  enough to audit, and a rule that makes bad text can be deleted in one line.
- **Do not use it to misrepresent authorship.** Cleaning up your own draft is
  fine. Submitting AI text as your own is not, and no rewriter fixes that.
- English only. Not designed for code, poetry, or non-English text.

## Development

```sh
make test    # python3 -m unittest discover -s tests -v
make bench   # timing and peak RSS
make serve   # local UI on 127.0.0.1:8765
make app     # build and install AI Humanizer.app
```

The 52 tests cover the things that are easy to break: contractions and their
exceptions, dash handling, clause-safe splits, determinism, idempotence, change
counts, model discovery and warnings, the HTTP server and the CLI. CI runs the
suite plus a real server smoke test and a `pip install .` check on Ubuntu 22.04
for Python 3.9, 3.12 and 3.13; macOS jobs run once a repo is public.

Adding a rule is data, not code: append a pair to `REPLACEMENTS`, a phrase to
`CLICHES`, or a verb to `THAT_VERBS`, then add a test with the sentence that used
to break.

## Project layout

```
ai_humanizer/
  text.py          segmentation, tokenising, contraction matching
  humanize.py      the rewrite pipeline and change counters
  lexicons.py      every word list and rule, in plain data
  local_models.py  Ollama discovery, inference and safety checks
  providers.py     free-tier provider config, no requests
  server.py        stdlib http.server, loopback only, JSON endpoints
  ui/              index.html, app.css, app.js — no framework, no build step
  cli.py           argparse front end, JSON mode, models, providers, bench
tests/             52 unit, server, CLI and model-discovery tests
docs/              HOW-HUMANS-WRITE.md — the research behind the rules
packaging/macos/   install-app.sh builds /Applications/AI Humanizer.app
bench/             measure.py reproduces the memory table
```

## FAQ

**Which engine should I use?** Quick rules by default: instant, free, and it
cannot invent facts. Reach for a local model when a paragraph needs real
restructuring, and read the result carefully.

**Does it detect AI text?** No. It rewrites. Detection is a different project with
different incentives: [topframe-detect](https://github.com/samckaplan/topframe-detect).

**Will it make a detector call my text human?** No guarantee, and that is not the
goal. It removes measurable surface tells; structure, specificity and
truthfulness are yours to fix.

**Does it send my text anywhere?** Quick rules: no. Model mode: only to the local
Ollama server, and only when cloud features are disabled.

**Why not call a hosted API?** A draft is usually private, and a local model
keeps the whole loop on the machine. `providers` prints the demo endpoints if you
want to compare outside the app.

**Can I run it without a model download?** Yes — that is the default. The repo has
no model weights and the rule engine has no dependencies.

**Does it work on long documents?** Quick rules: yes, a 93,000-word book takes
about a second and 21 MB. Model mode: 6 KB per draft.

**Is it deterministic?** Quick rules are, for a fixed `--seed`. Model mode is not;
it samples.

**Can I add my own clichés?** Yes, edit `CLICHES` or `REPLACEMENTS` in
`ai_humanizer/lexicons.py`.

## Roadmap

Not promises, just the obvious next steps:

- sentence-level diff highlighting instead of word-level
- a `--report` mode listing which rule changed which sentence
- streaming model output in the UI for long passages
- a Word or VS Code integration built on the HTTP API

## Related projects

- [topframe-detect](https://github.com/samckaplan/topframe-detect) — an
  explainable AI-text detector, kept separate on purpose.

## Contributors

- [@samckaplan](https://github.com/samckaplan)
- [@ollama123](https://github.com/ollama123)

## License

MIT. See [LICENSE](LICENSE). The Feather completion prompt is Apache 2.0; see
[NOTICE.feather](NOTICE.feather) and [LICENSE.feather](LICENSE.feather).
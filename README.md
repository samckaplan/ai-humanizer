# AI Humanizer

Feather's local writing editor for Apple Silicon. It streams rewrites through
Ollama and keeps the draft, diff, document import, protected facts and history
on the device.

## Run from source

1. Install a recent [Ollama](https://ollama.com/download). Enable
   [local-only mode](https://docs.ollama.com/faq#how-do-i-disable-ollamas-cloud-features)
   and restart Ollama. A terminal-managed instance can start with
   `OLLAMA_NO_CLOUD=1 ollama serve`.
2. Install [Go](https://go.dev/dl/), then start the editor from this checkout.

   ```sh
   cd app
   go run .
   ```

3. In the model picker, copy an install command, run it in Terminal, and click
   **Refresh models**. Select **Use model** to start editing.

| Ollama preset | Install |
| --- | --- |
| [Open Humanizer 4B](https://huggingface.co/akhaliq/open-humanizer-4b) | `ollama pull hf.co/akhaliq/open-humanizer-4b:Q4_K_M` |
| [GoHumanize 4B](https://huggingface.co/gohumanize/gohumanize-open-humanizer) | `ollama pull hf.co/gohumanize/gohumanize-open-humanizer:Q4_K_M` |
| [Original Humanizer 12B](https://huggingface.co/jialinyyzz/humanizer) | `ollama pull hf.co/jialinyyzz/humanizer:Q4_K_M` |

The editor budgets context using RAM, weight size, and Ollama's model metadata.
It sends a draft whole when the prompt and expected rewrite fit. Oversized
drafts are grouped into longer sections with resumable progress. Short or
length-limited rewrites retry once. Interrupted streams cannot become completed
results. Review generated text for changes in meaning, names, dates, and numbers.

## Build the native app

See [desktop build and mock QA instructions](app/README.md). The repository also
includes the [original model's standalone Python tools](humanizer/) and their
tests. The desktop app is configured for loopback Ollama and the presets above.

## Research

See the [research report on human-centered text revision](docs/HUMANIZING_TEXT_RESEARCH_REPORT.md)
for an evidence-based guide to preserving meaning and voice, how GPTZero and
other detectors work, ethical revision of AI drafts, and detector limitations.

## Attribution

Feather desktop integration derives from
[Stephen Yu's Humanizer Local Model](https://github.com/sgaofen/humanizer-local-model).
The imported source keeps its [Apache 2.0 license](LICENSE), [NOTICE](NOTICE),
and bundled font licenses. The earlier ai-humanizer implementation remains in
this repository's Git history under its original license.

const HEADROOM = 384;

// There is no native Ollama tokenize endpoint. Allow headroom and disable upstream truncation.
export function ollamaTokens(draft) {
  let latin = 0, wide = 0;
  for (const ch of draft) {
    if (ch.codePointAt(0) > 0x2ff) wide++;
    else latin++;
  }
  return Math.ceil(latin / 3.2 + wide * 1.65);
}

export function ollamaBudget(draft, capacity, retry = false) {
  const tokens = ollamaTokens(draft);
  const input = tokens + 256; // Model template and editor instructions.
  const requested = Math.max(256, Math.ceil(tokens * (retry ? 1.75 : 1.25)) + 128);
  if (!capacity || input + Math.min(requested, Math.max(256, tokens)) + HEADROOM > capacity) return null;
  const window = Math.min(capacity, Math.max(4096, 2 ** Math.ceil(Math.log2(input + requested + HEADROOM))));
  return { window, output: Math.min(requested, window - input - HEADROOM) };
}

export function ollamaSectionPlan(capacity, overflow = false) {
  const max = Math.max(256, Math.floor((capacity - 896) / (overflow ? 3.8 : 2.45)));
  return { target: Math.max(192, Math.floor(max * 0.86)), max };
}

export function completeOllamaRewrite(draft, output, final) {
  if (!final || final.stop_type !== 'eos' || !output.trim()) return false;
  const source = ollamaTokens(draft);
  return source < 100 || ollamaTokens(output.trim()) >= source * 0.28;
}

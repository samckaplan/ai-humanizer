// Presets use existing OpenAI-compatible proxy; no runtime/model installation.
export const PROVIDERS = {
  openrouter: { url: 'https://openrouter.ai/api/v1', model: 'google/gemma-4-31b-it:free' },
  lmstudio: { url: 'http://127.0.0.1:1234/v1', model: '' },
  ollama: { url: 'http://127.0.0.1:11434/v1', model: '' },
  custom: { url: '', model: '' },
};

export function chatRequest(ext, draft, sampling, maxTokens) {
  const humanizer = /humanizer/i.test(ext.model || '') && ext.provider !== 'openrouter';
  const messages = humanizer ? [] : [{ role: 'system', content: 'Rewrite the supplied draft for clear, natural prose. Preserve its meaning, voice, formatting, every fact, number, unit, date, name, quotation, citation, URL, negation, uncertainty and attribution. Keep protected placeholders exactly once, unchanged and in order. Add no claims. Return only the rewritten draft, without commentary.' }];
  messages.push({ role: 'user', content: draft });
  return { ...(ext.model ? { model: ext.model } : {}), messages,
    temperature: sampling.temperature, top_p: sampling.top_p,
    max_tokens: ext.provider === 'openrouter' ? Math.max(2048, maxTokens) : maxTokens, stream: true };
}

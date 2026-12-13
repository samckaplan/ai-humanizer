import assert from 'node:assert/strict';
import test from 'node:test';
import { ollamaBudget, ollamaSectionPlan, completeOllamaRewrite } from '../web/js/ollama.js';

test('drafts use the smallest sufficient context and split only when necessary', () => {
  const draft = 'The whole paragraph should stay in context for the rewrite.\n\n'.repeat(220);
  assert.equal(ollamaBudget(draft, 4096), null);
  assert.equal(ollamaBudget(draft, 32768).window, 16384);
  assert.equal(ollamaBudget('A short draft.', 32768).window, 4096);
  assert.ok(ollamaSectionPlan(32768).target > ollamaSectionPlan(4096).target * 5);
  assert.ok(ollamaBudget(draft, 32768, true).output > ollamaBudget(draft, 32768).output);
});

test('premature EOS and unconfirmed output cannot become successful rewrites', () => {
  const draft = 'One paragraph needs context from the next paragraph.\n\n'.repeat(60);
  assert.equal(completeOllamaRewrite(draft, 'An opening sentence.', { stop_type: 'eos' }), false);
  assert.equal(completeOllamaRewrite(draft, draft, { stop_type: 'limit' }), false);
  assert.equal(completeOllamaRewrite(draft, draft, null), false);
  assert.equal(completeOllamaRewrite(draft, draft, { stop_type: 'eos' }), true);
});

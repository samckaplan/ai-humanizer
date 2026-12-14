# Making Machine Text Human

## A Deep Research Report on the Science, Craft, and Ethics of Text Humanization

**Repository:** `samckaplan/ai-humanizer`
**Branch:** `arena/cbd281ce-ai-humanizer`
**Compiled:** December 2026
**Status:** Living research document

---

## Abstract

Text humanization — the practice of transforming machine-generated prose into writing that reads, feels, and statistically behaves like human writing — has become one of the contested frontiers of applied language technology. It sits at the intersection of computational stylometry, natural-language generation, adversarial machine learning, writing pedagogy, and academic-integrity policy. This report presents a comprehensive research synthesis of that field. It answers five questions: (1) What measurable properties make human writing human? (2) Why does machine-generated text betray itself, and how reliably can that betrayal be detected? (3) What theoretical limits bound both detection and evasion? (4) What techniques — at generation time, at edit time, and in automated pipelines — actually change the statistical and rhetorical profile of a text? (5) How should humanization be measured, governed, and practiced responsibly?

The report draws on peer-reviewed work in stylometry and authorship attribution (Burrows's Delta; function-word idiolect studies), large-scale empirical detection benchmarks (RAID's 6.3 million texts), the landmark bias findings of Liang et al. (2023) on non-native English writers, the impossibility results of Sadasivan et al. (2023) on detection under paraphrase, watermarking research from Kirchenbauer et al. (2023) through Dathathri et al. (2024) and its forensic critiques (2025–2026), corpus linguistics of AI vocabulary (Kobak et al.'s 15-million-abstract study), reader-perception experiments (Sears & Weisberg, 2026), and the engineering practice embedded in this repository's own humanizer implementation (`humanizer/hz.py`, `textmetrics.py`, `copy_rate.py`).

The central finding is dual. First, humanization is *partially* solvable as an engineering problem: the strongest levers are structural (sentence-rhythm variance, specificity of reference, register variation, deletion of formulaic connectives) rather than lexical (synonym substitution), and they are well documented across dozens of studies. Second, "undetectability" as a permanent guarantee is *theoretically unavailable*: detection quality is bounded by the total-variation distance between human and machine text distributions, and that distance shrinks precisely as humanization succeeds. Humanization is therefore not a state to be achieved but a moving equilibrium in an arms race — one that must be governed by ethics as much as by engineering, because the same techniques that protect a legitimate writer's voice also defeat the safeguards institutions rely on.

The report closes with a practical playbook, an engineering blueprint grounded in this repository, a measurement methodology that does not depend on third-party detector scores, and a set of open research problems.

---

## Table of Contents

- **Part I.** Framing: What "Humanization" Means and Why It Matters
- **Part II.** The Science of Human Authorship — Stylometry, Idiolect, and Rhythm
- **Part III.** Why Machine Text Reads as Machine — The Linguistic Fingerprints of LLMs
- **Part IV.** The Detection Landscape — How Machines Are Caught
- **Part V.** Theoretical Limits — Why Perfect Detection (and Perfect Evasion) Is Impossible
- **Part VI.** Generation-Time Humanization — Writing It Right the First Time
- **Part VII.** Edit-Time Humanization — The Craft of Rewriting by Hand
- **Part VIII.** Automated Humanization Pipelines — Paraphrasers, Reconstructors, and Models
- **Part IX.** Watermarks and How They Interact with Humanization
- **Part X.** Measurement — How to Know When Text Is Humanized
- **Part XI.** Engineering Blueprint — Designing a Humanizer System (Lessons from This Repository)
- **Part XII.** Ethics, Law, and Policy — The Responsible Practice of Humanization
- **Part XIII.** Playbooks — Humanization by Use Case
- **Part XIV.** Open Problems and Future Directions
- **Appendix A.** The Lexical Tells Compendium
- **Appendix B.** The Technique Checklist (71 Techniques, Ranked)
- **Appendix C.** Prompt Library
- **Appendix D.** Metric Reference
- **References**

---

# Part I. Framing: What "Humanization" Means and Why It Matters

## 1.1 A working definition

**Text humanization** is the deliberate modification of a text's statistical, structural, and rhetorical properties so that it more closely resembles the output distribution of human writers — for one or more of three distinct goals, which are often conflated but should be separated:

1. **Quality humanization.** Making the text *better to read*: more specific, more rhythmic, more coherent, less padded. This goal is aligned with the reader's interest and is almost always worth pursuing regardless of any detector.
2. **Voice humanization.** Making the text sound like *a particular person* — matching an idiolect, a brand voice, a register, an emotional temperature. This is style transfer, and it is legitimate authorship work.
3. **Detectability humanization.** Lowering the probability that an automated classifier labels the text as machine-generated. This goal is contested: it is legitimate for a writer who used AI as a drafting tool and wishes their final work to be judged on its merits, and it is illegitimate when used to conceal policy-violating use of AI in a context where AI use is prohibited or must be disclosed.

Most techniques serve all three goals at once. A sentence with a concrete number in it ("a 340% spike") is more informative (goal 1), more distinctive (goal 2), and less statistically average (goal 3) than "a significant increase." This convergence is not an accident: detectors were trained to approximate human judgment about what good, characteristic writing looks like, so improving the writing usually moves the statistics too. The ethical fault line is not in the techniques but in the *intent and context* of their use — a theme developed in Part XII.

## 1.2 Why the problem exists

Three developments made humanization a field rather than a chore:

- **Generation asymmetry.** Autoregressive language models are trained to predict the next token; their decoding defaults (greedy or near-greedy sampling) systematically select high-probability continuations. The result is prose that is fluent but statistically flat (Part III).
- **Detection deployment at scale.** Commercial detectors (GPTZero, Turnitin, Originality.ai, Winston, ZeroGPT, Pangram) and institutional policies now mediate access to education, publishing, and employment. Detection is no longer a research curiosity; it is an adversarial environment (Part IV).
- **An arms race with theoretical depth.** Every humanization advance provokes a detector retraining; every detector advance provokes a new humanization method. Sadasivan et al. (2023) proved this race has a mathematical floor: as machine text approaches the human distribution, no detector can keep both false-positive and false-negative rates low (Part V).

## 1.3 The dual-use framing used in this report

This report is written as *defensive and educational research*. It describes humanization techniques because (a) they are already published across dozens of papers, benchmarks, and commercial blogs; (b) understanding them is prerequisite to building better detectors, better writing tools, and better policy; and (c) the dominant real-world harm in this space is not evasion — it is false accusation of innocent writers, especially non-native English speakers (Liang et al., 2023; Weber-Wulff et al., 2023). Where a technique primarily enables concealment of prohibited AI use in high-stakes assessment, this report says so explicitly and discusses the policy response rather than optimizing the attack.

---

# Part II. The Science of Human Authorship — Stylometry, Idiolect, and Rhythm

To humanize a text, one must first know what distinguishes human writing in the first place. The oldest and best-developed answer comes from **stylometry**: the statistical measurement of style.

## 2.1 Stylometry: a century of authorship attribution

Stylometry treats a text as a vector of measurable features — word frequencies, punctuation rates, sentence-length distributions, part-of-speech patterns — and asks which author, genre, or source produced it. Its modern canon includes:

- **Most-frequent-word (MFW) analysis and Burrows's Delta.** Burrows (2002) showed that the frequencies of the ~100 most frequent words — overwhelmingly *function words* (the, of, and, but, rather, to) — normalized as z-scores and averaged as absolute differences, reliably cluster texts by author. The method underpins computational literary studies and is the standard reference implementation in tools like the `stylo` package (Evert et al., 2017).
- **The Federalist Papers.** The classic demonstration that function-word frequencies can attribute disputed essays to Hamilton, Madison, or Jay with high confidence — a case where *content* was deliberately controlled for and *style* carried the signal.
- **Function words as the carrier of idiolect.** Arjun & Levitan (2005) and subsequent work found frequent words — mostly function words — outperform content words for authorship. A 2026 multilingual study in *Humanities and Social Sciences Communications* confirmed this across Chinese, English, and Japanese literary corpora: extracting only the frequencies of the top-120 most common words/characters and classifying with a small neural network achieved **>98% average accuracy**, with SHAP analysis showing discriminative evidence concentrated in *function words, particles, pronouns, and punctuation* rather than topic vocabulary.

Why function words? Because they are **chosen unconsciously**. Nobody deliberates over "of" versus "from." Their frequencies are stable per author, resistant to conscious manipulation, and largely independent of topic — exactly the properties a style fingerprint needs. As Hoover (2009) put it, their frequencies "should be especially resistant to intentional authorial manipulation, and so should reveal authorial habits that remain relatively constant across a variety of texts."

## 2.2 What stylometric features actually exist

A complete inventory of features used in modern authorship and AI-vs-human work (synthesized from Evert et al., 2017; the 2026 idiolect study; El Attar et al. 2026's 284-feature analysis; and the 47-feature stylometric corpus study reported by TextPulse):

| Feature family | Examples | Signal |
|---|---|---|
| Function-word frequencies | the, of, and, but, rather, just, quite | Unconscious habit; topic-independent |
| Sentence-length distribution | mean, SD, coefficient of variation, max−min range | Rhythm; hard to fake deliberately |
| Lexical richness | type-token ratio (TTR), moving-average TTR, hapax legomena rate, vocabulary entropy | Breadth of vocabulary; repetition habits |
| Word-level statistics | mean word length, % words ≥7 letters, long-word rate | Register and education effects |
| Punctuation habits | comma/semicolon/dash/colon rates, question/exclamation rates, quote rate | Learned early, rarely revised |
| POS patterns | POS bigrams, noun/verb/pronoun ratios, nominalization rate | Syntactic fingerprint |
| Syntactic structure | parse-tree depth, dependency distance, clause count | Complexity and planning depth |
| Discourse/rhetorical | connective openers, hedge density ("perhaps", "tends to"), booster density ("clearly", "certainly"), transition phrases | Stance and argumentation habits |
| Openers/repetition | sentence-opener repetition rate, repeated n-grams | Rhythmic habits |
| Psycholinguistic/emotional | affect scores, concreteness, personal-pronoun rate | Emotional grounding |
| Information-theoretic | perplexity, per-sentence surprisal variance, token-rank histograms | Predictability profile |

Two properties matter more than the individual features: **(a) independence from content**, and **(b) resistance to conscious control**. The best humanization techniques target features in that same zone — the ones a writer cannot easily think about while writing, which is why *structural* edits (rhythm, order, specificity) beat *lexical* edits (synonym swaps).

## 2.3 Burstiness: the rhythm of human prose

**Burstiness** was imported from information theory and network science, where it describes the unevenness of inter-event timing in a point process (Altmann, Pierrehumbert & Motter, 2009, showed word-occurrence gaps follow stretched-exponential rather than exponential distributions — words come in bursts, lulls, and clusters). Applied to text, burstiness characterizes variance in sentence length and in per-sentence predictability across a document.

A convenient normalized form (as used in the MultipleChat technical analysis):

```
B = (σ_L − μ_L) / (σ_L + μ_L)      B ∈ [−1, 1]
```

where `L` is sentence length in words, `μ_L` the mean, `σ_L` the standard deviation. `B → −1` indicates perfectly regular spacing (metronomic prose), `B = 0` Poisson-like variance, `B → 1` highly irregular, bursty patterns. A simpler and more common operationalization is the **coefficient of variation** `CV = σ_L / μ_L`, or simply the SD of sentence word counts.

The empirical separation is consistently reported:

- **Human writing:** burstiness scores roughly **0.6–1.2** on the standard scale; sentence-length SD typically >8 words; ranges spanning a 4-word fragment next to a 38-word sentence.
- **AI output:** scores cluster around **0.18–0.40**; most sentences land in a 15–25-word band; per-sentence surprisal stays in a narrow corridor.

Crucially, a text can have *high average perplexity but low burstiness* and still read as machine-written — flatness across sentences is itself a fingerprint of statistical generation. Human writers vary for reasons models rarely produce spontaneously: an emotional beat forces a short sentence; a parenthetical thought stretches another; three brief statements create urgency before a long weighing of two opposing ideas.

## 2.4 Perplexity: the predictability of word choices

**Perplexity** measures how well a probability model predicts a sequence. For a model `M` and text `x = (x_1 … x_N)`:

```
PPL_M(x) = exp( −(1/N) · Σ_i log p_M(x_i | x_<i) )
```

It is the exponentiated average negative log-likelihood — equivalently, the exponentiated cross-entropy loss. Low perplexity means each word was what the model expected; high perplexity means the model was often surprised.

Perplexity is **model-relative**: the same passage scores differently under GPT-2, LLaMA, or a human-trained probe. This single fact explains much of the confusion in public debate about detector scores (two tools disagreeing is not evidence that either is "wrong" — they are measuring different things).

Reported magnitudes vary by study and probe, but the ordering is stable: human writing averages materially higher perplexity than model output. One widely cited calibration puts human writing around 80–100 perplexity units against GPT-4's 20–30 under a particular probe; the *Stroke* journal's computational study of scientific essays found AI essays at a median perplexity of 7.2 versus 15.0 for human essays (p < 0.001). The absolute numbers matter less than the gap and its consistency.

**Important caveat:** perplexity is not a quality score. Random word salad has enormous perplexity. Carefully edited, plain, clear human prose can have low perplexity. This is precisely why perplexity-only detection produces false positives on careful writers — and on non-native writers (Part IV.5).

## 2.5 The cognitive roots of style

Why do humans produce bursty, variable, idiolect-bearing text? Several mechanisms, each of which suggests a corresponding humanization lever:

1. **Memory and specificity.** Humans write what they *know and remember*. A recalled number, a name, a dated incident is inherently low-probability under a language model's prior but high-probability under the author's memory. *Lever: insert genuine specifics.*
2. **Rhetorical rhythm.** Humans breathe, pause, and emphasize. Sentence length tracks emphasis and emotion, not an average. *Lever: vary sentence length deliberately.*
3. **Audience modeling in real time.** Humans shift register mid-piece as they notice the reader might be losing them. *Lever: allow controlled register shifts.*
4. **Imperfection and asymmetry.** Human text contains digressions, asides, unfinished thoughts, abrupt pivots, and uneven paragraph lengths. Models maintain parallelism and tidy closure. *Lever: permit (deliberate, controlled) asymmetry.*
5. **Opinion and stance.** Humans commit to claims, hedge selectively, and occasionally overreach. Models average toward safe, balanced, motivational phrasing. *Lever: take positions.*
6. **Writing process artifacts.** Real drafts carry the marks of revision: a sentence restructured halfway, a word choice that follows from an earlier one three paragraphs back. *Lever: restructure, don't just rephrase.*

The next part catalogs how models fail to reproduce these mechanisms, and how consistently that failure is measurable.

---

# Part III. Why Machine Text Reads as Machine — The Linguistic Fingerprints of LLMs

## 3.1 The generative cause

An autoregressive language model emits a token by sampling from `p(x_i | x_<i)`. Under greedy decoding it always takes the argmax; under nucleus sampling with low temperature it stays in the distribution's head. Because the model was trained on the aggregate of human text and optimized (via RLHF and preference tuning) toward raters' judgments of helpfulness, its default output sits in the **high-probability, high-consensus region** of the human distribution — the stylistic mean of millions of writers.

Three consequences follow mechanically:

- **Low perplexity.** Every word is locally unsurprising to a similar model.
- **Flat burstiness.** Sentences are composed from locally probable constructions, so their length and surprisal regress to the mean.
- **Regression to register.** Preference tuning pulls output toward a "helpful assistant" register: formal, structured, positive, motivational, symmetric, and hedged — a style that belongs to no particular writer.

## 3.2 What the empirical studies measure

A large and convergent literature now documents the differences. The most useful findings:

### 3.2.1 Corpus-level linguistic contrasts

- **Liang et al. (2023, *Patterns*)** — the landmark study: seven commercial detectors flagged **61.22% of 91 TOEFL essays by non-native English writers** as AI (and 97.8% were flagged by at least one detector), versus ~5% for native-written essays. Flagged essays had significantly lower perplexity. When ChatGPT *rewrote the TOEFL essays with more sophisticated vocabulary*, the false-positive rate fell to **11.6–12%**; when it *simplified* eighth-graders' vocabulary, misclassification rose from 5% to 57%. **Detector scores key on style, not authorship.**
- **Kobak et al. (2024/2025, *Science Advances*)** — 15.1 million PubMed abstracts (2010–2024). Post-ChatGPT vocabulary spikes were "almost entirely style words": *delves* ran at ~**28×** its expected 2024 frequency, *underscores* ~14×, *showcasing* ~11×. They estimated **≥13.5% of 2024 abstracts** carry vocabulary evidence of LLM assistance, exceeding 40% in some countries/journals. A cluster of ten otherwise unremarkable connectors (*additionally, comprehensive, notably, within*, …) became statistically unusual *as a group* — no single word means anything, four or five in one abstract do.
- **Linguistic comparison of human vs. AI content (2026, PMC)** — LIWC and SAGE analysis of Portuguese factual/fake news written by humans vs. GPT-4o, Mistral Large, Llama 3.3: AI text is systematically **more formal, more positive, more motivational, more certain, less anxious, less angry**, with fewer informal/netspeak expressions (−54% to −83% on informal categories), more numbers and symbols, and less personal reference. Humans show greater length variation and stronger negative emotion.
- **Automated linguistic-feature study (arXiv 2407.03646)** — 94 measures across phonology, morphology, syntax, lexis; 9,201 observations. AI essays showed *structural uniformity*: identical introductions-to-conclusion templates across generations. Significant differences with large effect sizes: **more nouns and coordinating conjunctions, more adjectival modifiers and conjuncts, more difficult/content words; fewer pronouns, auxiliaries, and function words** in AI text (nominal loading). LASSO identified pronoun and auxiliary ratios as strongly negative (human) predictors and noun ratio as positive (AI).
- **Systematic 284-feature analysis (El Attar et al., 2026, arXiv 2606.04177)** — 27→30 LLMs, 10 text domains, interpretable features only. A feature-only classifier reached **83.2% Macro-F1 / 0.969 AUROC** in-domain and **81.1% Macro-F1 / 0.883 AUROC** on unseen domains *and* unseen models. The single most robust feature area across all model families and domains was **lexical richness** (removing it cost 14.3 points in-domain and was the only area whose removal consistently hurt out-of-domain performance). Most other proposed indicators proved **strongly context-dependent** — a crucial warning against overfitting to one telling.
- **Stylometric corpus study (TextPulse, 2026)** — 121,092 texts (60,306 human academic texts + 60,786 matched AI *rewrites* of the same texts, so topic is controlled). A logistic regression on 47 stylometric features reached **AUC 0.936 / 86.4% accuracy**; gradient boosting reached **AUC 0.961 / 89.5%**. Features pushing toward *AI class*: passive voice, long-word rate, mean word length, lexical diversity, −ly adverb rate, nominalizations, "furthermore", "underscore", "pivotal". Features pushing toward *human class*: **high sentence-length variation, repeated sentence openers, connective sentence openers**. Notably, *the human texts most often falsely flagged* were those whose authors "use precise long vocabulary, write in the passive voice of their field, vary their word choice, and keep their sentence rhythm flat" — careful academics read as machines.
- **Three-way hybrid classification (Nature *Scientific Reports*, 2026)** — 161,788 samples: human-written vs. AI-generated vs. **AI-rephrased**. AI-rephrased text occupies a middle distribution: closer to human on surface variation but still compact; sentiment for both AI classes clusters tightly near positive while humans show wide spread including negative extremes. This is direct evidence that *surface paraphrasing does not fully restore the human distribution*.

### 3.2.2 Structural and discourse-level tells

Synthesizing the studies plus editor-facing research (Wikipedia's *Signs of AI writing* guide; CoGrader 2025 signals; Juzek & Ward, COLING 2025):

1. **Template symmetry.** Identical or near-identical introduction and conclusion frames across unrelated documents; topic-sentence-first paragraph plan repeated mechanically.
2. **The rule of three.** Lists of exactly three parallel items, three adjectives, three examples — a rhythm preference models exhibit and humans do not consistently.
3. **Negative parallelism.** "It's not just X, it's Y." "Not only … but also." A signature construction readers learn to spot (Weisberg noted it explicitly as a tell alongside the em dash).
4. **Formulaic connectives.** *Furthermore, Moreover, Additionally, In conclusion, It is important to note, In today's fast-paced world* — sentence-initial signposts at rates humans rarely sustain.
5. **Em-dash and colon punctuation habits.** Heavy em-dash use for clause-punching (sales-copy style), semicolon/colon regularity, tidy comma splicing.
6. **Hedging without commitment.** Uniform epistemic hedging ("may", "can help", "tends to") across claims of differing strength — versus humans who hedge selectively and assert elsewhere.
7. **Empty analogies and throat-clearing.** "It's like …" comparisons that add no information; paragraphs that only announce what comes next.
8. **Forced closure.** Every paragraph and section ends with a summarizing sentence that restates what was already clear.
9. **Emotional flatness.** Positive/motivational tilt, suppressed anger/anxiety/disgust, sentiment variance compressed (Section 3.2.1).
10. **Nominal density.** More nouns, fewer pronouns and auxiliaries; "utilize" for "use"; Latinate wrappers around simple actions (*facilitate* → help, *leverage* → use, *implement* → do).
11. **Thinness of substance.** Claims without concrete evidence; "many experts argue" without a named expert; plausible-sounding but unverifiable specifics.
12. **Uniform paragraph length.** Even block sizes; humans alternate one-liners with long expositions.

### 3.2.3 The "tell words" — and why lists rot

Appendix A compiles the measured lexical tells. The mechanism behind them matters more than the list:

- **RLHF preference is the suspected root cause.** Juzek & Ward (COLING 2025) showed human preference raters consistently rated formal-sounding text as higher quality, so models learned that *delve* reads as "thoughtful" and overused it. Reader-reaction experiments found passages rated *better* when marker words were removed — the words added no insight.
- **The lists contaminate their own evidence.** After "delve" was publicly called out in 2024, its rate in new papers dropped sharply (Geng & Trotta, ACL Findings 2025); Wikipedia's field guide shows tell-word eras: *delve/tapestry/testament/meticulous/intricate* (2023–mid 2024) → *align with/fostering/showcasing* (mid 2024) → *emphasizing/enhancing/highlighting* (2025+). Meanwhile the Max Planck Institute found these words rising in *unscripted human speech* after ChatGPT — we are learning the machine's vocabulary.
- **Density, not presence, is the signal.** One *delve* means nothing; a cluster of two tier-1 words plus scattered tier-2 words in one paragraph is a signal. Juzek & Ward specifically failed to find regional (e.g., Nigerian or British) concentration for "delve" in the International Corpus of English — but other analysts note it *is* ordinary formal English in some registers, which is exactly how innocent writers get caught.

**Design implication:** any humanization system that merely bans a word list is fighting yesterday's tells. The durable levers are the structural ones.

## 3.3 What human readers notice — and what they don't

Reader-perception research adds a twist that reframes the whole enterprise:

- **Sears & Weisberg (2026, *Judgment and Decision Making*, "Bot or not")** — 2,587+ participants, three literary short stories vs. ChatGPT-4.0 counterparts (~1,000 words each). In blind paired comparisons, participants identified the machine text **39.39% of the time** (experiment 2 — significantly *below* chance) and **51.97%** (experiment 3 — chance). Meanwhile, AI stories scored *higher* on perceived quality (1.54 vs. 0.97) and immersion (1.42 vs. 1.00) — and *the same text* was rated higher when labeled human-written regardless of origin. Literary expertise did not help; **self-reported AI literacy did** (each point → ~14–33% higher odds of correct identification). AI-literate readers spotted tells like the em dash and "it's not just X, it's Y."
- **Educators are not better.** Fleckenstein et al. (2024): experienced educators correctly identified AI-generated essays only **38%** of the time, novices worse, both overconfident. Scarfe et al. (2024): **94%** of 100%-AI exam submissions went undetected by human markers — and AI responses outperformed real students by half a grade boundary. Kofinas et al. (2025): suspicion of AI use *downgraded genuine work* judged "too perfect."
- **The fluency paradox.** AI prose is rated highly precisely because it is smooth, direct, and easy to process; literary fiction is often deliberately hard. "Human" in the quality sense and "human" in the provenance sense come apart — which is why *quality humanization* (rough edges that carry meaning) and *voice humanization* (specificity, stance) are more honest goals than statistical camouflage.

**Takeaway:** the humanization that matters most is the kind that makes writing *more* specific, uneven, and opinionated — the qualities readers reward when they don't know the label, and the qualities detectors learn to look for.

---

# Part IV. The Detection Landscape — How Machines Are Caught

Humanization is defined against detection, so the field requires a precise map of what is being evaded.

## 4.1 A taxonomy of detectors

| Class | How it works | Examples | Strengths | Weaknesses |
|---|---|---|---|---|
| **Zero-shot statistical** | Score text with a reference LM; threshold perplexity / rank statistics | GLTR (2019, token-rank coloring), early GPTZero | No training data; transparent | Fragile; prompt- and probe-sensitive |
| **Curvature methods** | Machine text sits at local maxima of log-probability; perturb and measure the drop | DetectGPT (Mitchell et al., ICML 2023; fake-news AUROC 0.81→0.95), Fast-DetectGPT (conditional curvature; ~75% relative gain, faster) | Principled; no labeled data | Expensive; surrogate-model dependent |
| **Ratio methods** | Compare two models' perplexities of the same text | **Binoculars** (Hans et al., ICML 2024): observer/performer perplexity ratio; >90% of ChatGPT samples at 0.01% FPR, never trained on ChatGPT | Excellent at low FPR; prompt-robust | Loses 36.1 points under synonym swaps (RAID) |
| **Supervised classifiers** | Fine-tune a transformer (RoBERTa, DeBERTa) on labeled human/AI pairs | OpenAI classifier (shut down), RADAR (adversarially trained), many commercial engines | Learns subtle combos; strong in-domain | Retraining treadmill; cross-model drops |
| **Retrieval / database** | Match against stored known generations | Krishna et al. (2023) retrieval detector | Catches verbatim reuse | Recursive paraphrase: 100%→<60% (Sadasivan et al.) |
| **Watermarks** | Bias token sampling with a keyed signal; detect statistically | KGW green-list, Unigram, **SynthID-Text** (Dathathri et al., *Nature* 2024), OpenAI **textGrain** (2026) | Provenance-like evidence when intact | Requires generator cooperation; stripped by paraphrase (Part IX) |
| **Human judgment** | Readers/editors guess | Fleckenstein 2024; Scarfe 2024 | Context-rich | ~38–50% accuracy; biased |
| **Hybrid / process evidence** | Draft histories, viva, prompts, logs | Institutional best practice | Addresses actual authorship | Not a text property; needs policy support |

## 4.2 How a modern detector actually runs

Synthesizing DeepSmith's and TextSight's technical walkthroughs with the RAID implementations:

1. **Normalize and tokenize** (strip markup, handle Unicode).
2. **Score tokens** under one or more reference LMs → per-token probabilities, ranks, entropy.
3. **Extract features** at three levels: token (perplexity, rank histogram, low-rank token ratio), sentence (length mean/SD/CV, per-sentence surprisal variance, opener repetition), document (burstiness, transition density, paragraph-length variance, hedge/connective rates, lexical richness, punctuation profile).
4. **Classify** — either threshold a statistic, or feed features (or raw text) into a trained classifier producing `P(AI)`.
5. **Decompose** to sentence/segment level for reviewer display (Turnitin scores overlapping ~250-word segments; GPTZero reports per-sentence highlights).
6. **Threshold** — the operating point. Everything downstream of this choice determines the false-positive/false-negative trade.

The threshold is the moral center of the system: a low cutoff catches more AI and accuses more humans; a high cutoff is safer for humans and leaks more AI. RAID's methodology insists on reporting **accuracy at fixed FPR (e.g., TPR@FPR=5%)** precisely because headline accuracies are meaningless without the operating point.

## 4.3 Benchmark evidence: RAID and the shared task

**RAID** (Dugan et al., ACL 2024) is the field's reference benchmark: 6,287,820 texts (14,971 human documents; 509,014 base generations), 11 generators (GPT-2 XL → GPT-4, LLaMA 2 70B, Mistral 7B, MPT-30B, Cohere), 8 domains (news, Wikipedia, abstracts, reviews, Reddit, recipes, poetry, books), 4 decoding strategies (greedy/sampling × repetition penalty on/off), and 11 black-box attacks (paraphrase via DIPPER-11B, synonym swap, misspelling, homoglyph, zero-width space, whitespace, article deletion, number swap, case swap, British spelling, paragraph insertion). Headline results at 5% FPR:

- **Baseline accuracy (pooled):** Binoculars 79.6%, Originality 85.0%, RADAR 70.9%, Fast-DetectGPT 73.6%, GPTZero 66.5%, ZeroGPT 65.5%, GLTR 62.6%, LLMDet 35.0%, RoBERTa-GPT2 variants 56–59%.
- **Decoding matters:** commercial detectors 90% on greedy → 66% on sampling → 44% on sampling+repetition penalty. The repetition penalty alone costs up to **32–38 points** across detectors — and it makes text sound *more* human.
- **Cross-model generalization is poor:** RoBERTa trained on GPT-2 scores >95% on GPT-2 text but rarely >60% on other models in the same domain.
- **Attacks:** homoglyphs drop Originality 85.0%→9.3%; synonym swap drops Binoculars 79.6%→43.5%; some attacks *help* (T5 paraphrase raises RoBERTa-Large-GPT2 by +16.2 because the paraphraser moves text toward its training distribution).
- **Open-source detectors at naive thresholds are dangerous:** GLTR at 0.25 threshold shows 100% FPR; LLMDet 97.9%. Commercial tools are better calibrated (≤1.7% FPR at tested thresholds) — but their high headline accuracies tolerate correspondingly high FPRs.
- **The 2025 RAID shared task** showed the frontier: Pangram and Leidos reached **99.3%** (no attacks) and **97.7%** (with attacks) TPR@FPR=5% on the hidden test set — *but* with subjects and models represented in training. The gap between benchmark frontier and open-world deployment is the entire game.

## 4.4 Other evaluations worth knowing

- **Weber-Wulff et al. (2023), *International Journal for Educational Integrity*** — 14 tools (incl. Turnitin, GPTZero): **none exceeded 80% accuracy**; only five cleared 70%; systematic bias toward over-flagging humans.
- **Perkins et al. (2024)** — 7 detectors × 114 samples (805 tests): **39.5% accuracy** on unaltered AI text, **17.4%** under simple adversarial edits; 15% false-accusation rate on human controls.
- **OpenAI's own classifier** (Jan 2023): 26% true-positive, 9% false-positive; deemed "unreliable" under 1,000 characters; **shut down 20 July 2023**.
- **Pratama (2025), *PeerJ Computer Science*** — accuracy-bias trade-off: GPTZero reached 97.22% accuracy at 0% FPR on its sample but showed the clearest disparity (non-native authors of AI-assisted text: median AI-likelihood 22.50% vs. 9.50% native); DetectGPT zero-shot scored 54.63% — "virtually no better than random guessing" in that setting.
- **Turnitin** — describes its model as transformer-based word-probability learning (not explicitly perplexity/burstiness formulas), scores overlapping segments, advises never to use scores as the sole basis for action, reports higher false-positive incidence below 20% AI, and shipped an "AI bypasser detection" mode (Aug 2025) targeting unnatural synonym substitutions from paraphrasers.
- **The forensic critique (arXiv 2607.16010, 2026)** — three watermark schemes against Daubert/NIST forensic criteria: none satisfied more than two of five Daubert factors; SynthID's MarkLLM configuration scored 35/60 on a Forensic Readiness Scale.

## 4.5 Failure mode: the ESL false-positive crisis

The single best-documented failure has a name: **Liang et al. (2023)**. The structural cause is that second-language writing tends toward shorter sentences, lower lexical variety, fewer idioms — i.e., *lower perplexity and flatter burstiness*, exactly the machine signature. Consequences documented across the literature:

- 61.22% average false-positive rate on TOEFL essays; >half of essays misclassified by the group; 18/91 flagged by *all seven* detectors.
- The UK's Office of the Independent Adjudicator upheld complaints in 3 of 4 published AI-misconduct cases (2025); three involved international students. A student was recorded as "admitting AI paraphrasing" for *using Google to find synonyms*. Another student with autism was flagged twice for an innocent writing style.
- Documented harms: zeros, probation, lost scholarships, six-month misconduct processes, visa risk, emotional distress; lawsuits filed against universities (NBC News, 2026). Marley Stevens was punished for using Grammarly — a tool her university recommended.
- Institutional response: **UCLA and UC San Diego (2024), University of Waterloo (Sept 2025), Curtin University (Jan 2026)** discontinued Turnitin AI detection citing unreliability and wrongful-accusation risk; Cornell, MIT Sloan, and others recommend assessment redesign over surveillance. Turnitin's own CPO: scores are probabilistic, never the sole basis.

**Implication for humanization research:** a substantial share of "humanization" demand comes from writers who need their *genuinely human* text to stop being misread as machine text. Techniques that raise perplexity variance and lexical specificity help this group as much as any other — and the same techniques are what Part XII discusses in contested contexts.

## 4.6 The detector's dilemma in one picture

Every detector operates on a ROC curve whose shape is set by how far apart the human and machine distributions are (Part V). Moving the threshold slides along that curve; *humanization attacks move the curve itself*. RAID, Sadasivan et al., and the two-sided evaluation of arXiv 2610.18151 all show the same pattern: attacks that make AI text harder to catch *also* make innocent human text look more AI-like at fixed thresholds — up to 98% of attacked human text flagged when the threshold was calibrated to flag 1% of clean human text. **Evasion and false accusation are coupled.** Any policy that maximizes detection pressure necessarily maximizes wrongful-flag pressure on everyone else.

---

# Part V. Theoretical Limits — Why Perfect Detection (and Perfect Evasion) Is Impossible

## 5.1 The total-variation theorem

The deepest result in this field comes from Sadasivan, Kumar, Balasubramanian, Wang & Feizi, *"Can AI-Generated Text be Reliably Detected?"* (arXiv 2303.11156; revised 2024). Let `M` be the distribution of machine-generated texts and `H` the distribution of human texts. For any detector `D`:

```
AUROC(D) ≤ 1/2 + TV(M, H) − TV(M, H)² / 2
```

where `TV(M, H)` is the total-variation distance between the two distributions. As `TV → 0` (machine text becomes distributionally indistinguishable from human text), the best possible AUROC → 1/2 — a coin flip. The bound holds for *any* detector, including optimal ones, and makes no assumption that `H` is monolithic; it can be instantiated for specific styles, prompts, or paraphrase distributions.

**The paradox of humanization:** successful humanization *reduces* `TV(M, H)` — which is exactly what erodes detection. Conversely, a detector that insists on catching heavily humanized machine text must accept flagging human text whose distribution it now overlaps with. Reliable detection in both directions is mathematically unavailable once the distributions converge. The authors state it carefully: the result "does not imply that detection performance will necessarily become as bad as random, but that reliable detection may be unachievable."

## 5.2 The empirical companion: recursive paraphrasing

The same paper's attack validates the theory. **Recursive paraphrasing** — repeatedly rewriting with separate neural paraphrasers (DIPPER-11B, LLaMA-2-7B-Chat, T5-222M) — collapses detector families:

| Detector family | Before → After recursive paraphrase |
|---|---|
| Soft watermark (Kirchenbauer), TPR@1%FPR | 99.3% → **9.7%** (5 rounds); 99.8% → 80.7%/54.6% with DIPPER/LLaMA-2 at 1 round on OPT-13B |
| Zero-shot (DetectGPT), AUROC | 96.5% → **25.2%** (below chance) |
| Neural classifier (OpenAI RoBERTa-Large), TPR@1%FPR | 100% → **60%** |
| Retrieval-based (Krishna et al., designed against paraphrase) | 100% → **<60%** (one paper reports →25%) |
| PEGASUS paraphrase of watermarked text | accuracy 97% → 80% for +3.5 perplexity cost; green-token share 58% → 44% |

Quality degradation was mild: 70–83% of paraphrased passages rated high-quality for content, 88–89% for grammar; perplexity rose only 5.5 → 8.7–10.5; SQuAD-v2 QA accuracy largely intact. Two rounds were usually enough to push TPR@1%FPR below 50%.

## 5.3 Why surface attacks fail but structural ones work

Not all edits are equal. A useful processing-depth taxonomy (from the MultipleChat technical analysis, with RAID's attack results as evidence):

| Approach | Depth | Perplexity impact | Burstiness impact | Verdict |
|---|---|---|---|---|
| Synonym substitution | Lexical | Minimal | **None** | Doesn't move rhythm at all; RAID: −36 points on Binoculars but leaves structure intact |
| Article deletion / whitespace / homoglyph | Character | Noise, not signal | None | Destroys text for readers; two-sided evaluations show it *also* makes humans look AI-like |
| Syntactic transformation | Clause-level | Moderate | Slight | Useful but partial |
| Paraphrase model (one pass) | Surface-semantic | Moderate | Moderate | Erodes; detectors retrain on it |
| **Full rewrite by a different model** | Semantic-pragmatic | High | Significant | The only approach that changes the generative prior |
| **Human structural editing** | Semantic + intentional | High | High | Adds what no model prior has: memory, stance, specificity |

The **prior-preservation problem** explains why weak paraphrasers fail: a paraphraser is itself an LLM trained on the same distribution, so `PPL_M(Paraphrase(t)) ≈ PPL_M(t)` under a scoring model `M`. Meaning-preserving surface edits stay in the same region of meaning-space *and* style-space. The informal **cross-model rewriting theorem**: if model B rewrites model A's output, the resulting perplexity under A's probe is governed by *B's* generative prior — different training data, architecture, and RLHF objectives mean different statistics. This is why humanization pipelines that use a *different* architecture than the detector's probe, or a human editor, move the numbers while synonym-swappers don't.

## 5.4 The arms-race dynamic

The equilibrium is documented on both sides:

- Detectors respond by **training on paraphraser output** (Turnitin's "AI bypasser detection" mode targets unnatural synonym substitutions; RAID shows adversarially trained RADAR is far more stable under attack).
- Humanizers respond with **cross-model paraphrase chains, base-model vs. instruction-tuned differences, stochastic rewriting, and best-of-N selection against a scoring probe**.
- The **RAID shared task (2025)** proves the detector side still has headroom in-distribution (99%+ at 5% FPR) while open-world performance lags — headroom that closes only when training distributions match deployment distributions, which an adaptive attacker can always shift.

The strategic conclusion for practitioners: **chase no permanent score.** Optimize for writing quality first (which is robust to arms-race churn), treat detector scores as a noisy, moving diagnostic (never a target to be gamed at the expense of meaning), and remember that the people most harmed by score-chasing are the innocent writers on the other side of the threshold.

---

# Part VI. Generation-Time Humanization — Writing It Right the First Time

The cheapest humanization happens *before a draft exists*. Everything downstream is repair.

## 6.1 Why generation-time control works

Model output is a function of (prompt, examples, constraints, decoding parameters). Each is a lever:

- **Prompt framing** shifts the conditional distribution toward a register.
- **Few-shot examples** demonstrate rhythm, opener habits, and specificity far better than adjectives can describe them — the model pattern-matches what it sees on the page.
- **Hard constraints** (banned phrases, length bands, structure rules) force the decoder off its default pathways; models follow countable rules surprisingly well.
- **Decoding parameters** directly control the perplexity/burstiness profile of the output.

## 6.2 Prompting levers (evidence-graded)

**A. Persona and named audience.** A persona must cover four things to work: *role, experience level, audience, and relationship to that reader* (OpenAI's prompt-engineering guidance notes many prompts fail because audience/format/decision criteria were never given). Specificity beats adjectives: "a slightly impatient tech journalist who uses short paragraphs, occasionally starts sentences with 'Look,' and has strong opinions" works; "write like a human" gives the model nothing to imitate.

**B. Few-shot style transfer.** Paste 300–500 words of real writing and instruct: *"Copy: sentence length mix, how I open, word choice, how direct I am, how I use evidence. Ignore: the topics, product names, and any facts in the samples."* Research on style-transfer prompting (Nina Panickssery's pipeline, 2025) formalizes it: (1) collect 5+ samples in the target style; (2) have an LLM *describe* the style for the system prompt; (3) have an LLM generate a plausible prompt for each sample; (4) build a conversation history pairing those prompts with the original texts as assistant turns; (5) prepend it. The in-context pattern teaches the model that "the assistant responds in this voice" — analogous to many-shot jailbreaks, but for style. Explicitly append: *"avoid stereotypical, generic, or clichéd language: no 'it's not X, it's Y', no repeating the same concept in different words, no style over substance."*

**C. Hard constraints (countable rules).** Examples that reliably move statistics:
- "Vary sentence length between 5 and 40 words; never two consecutive sentences within 5 words of each other; insert a sentence of ≤5 words every 3–4 sentences; fewer than half the sentences in the 10–20-word band."
- "Never use: furthermore, moreover, additionally, in conclusion, it is important to note, delve, tapestry, crucial, leverage, robust, seamless."
- "Ban constructions: 'not just X but Y'; lists of three parallel adjectives; em dashes; a closing sentence that summarizes the paragraph; rhetorical questions as openers."
- "Every claim must name something concrete: a customer type, a task, a number, a timeframe. Where a number is missing, write [NEED: number] rather than inventing one."

**D. Instructions that raise perplexity legitimately:** "argue from experience", "include a specific anecdote", "state your position in the first sentence", "use one colloquial phrase in this academic paragraph", "include an aside in parentheses". Prompting alone typically drops detector scores substantially (reported ranges: from ~95% to ~40–60%) but rarely to zero — the statistical fingerprint of the default prior persists in the residual distribution.

**E. Structural instructions.** "Lead with the conclusion instead of building up to it." "Open with a question / a specific detail / a subordinate clause / a fragment." "Merge two paragraphs; move a supporting point to the beginning." Structural reordering attacks burstiness *and* organizational predictability — reported as the single highest-impact manual technique (15–25% score reduction in practitioner measurements).

## 6.3 Decoding parameters: the silent lever

RAID's results translate directly into generation advice (anyone controlling the sampler — which includes builders of humanizer pipelines like this repo):

| Parameter | Effect on text | Effect on detectability |
|---|---|---|
| Greedy / T=0 | Metronomic, most probable | **Easiest to detect** (commercial: 90% @5% FPR) |
| Sampling (T≈1.0, top-p 0.95) | More varied | −24 points for commercial detectors |
| Repetition penalty (θ=1.2) | Less loop-y, more human | **−32 to −38 points** across the board |
| Higher temperature (0.7→1.0→1.3) | PPL +40–60% → +80–120%; burstiness +0.12 → +0.22 | Lower detection, rising quality-degradation risk |
| Best-of-N + scoring | Generate 3–5 variants, keep the one with best quality/score | Reported as consistently effective; costs N× compute |

The quality/detectability trade at high temperature is real: more temperature = more human-like statistics *and* more drift, errors, and broken facts. The disciplined approach is moderate temperature + a fact-preservation check (Section X).

## 6.4 The "human sandwich"

A robust, cheap pattern from the practitioner literature: **write the introduction and conclusion yourself, from scratch**, and use AI only for body drafts (then edit those). Detectors weight opening/closing sections, and document-level statistics pull toward human ranges when the bookends are genuinely human — reported 15–25% score movement. It also produces the honest version of humanization: the framing and the takeaway really are the author's.

## 6.5 Drafting hygiene

- Generate in **sections of 300–600 words** and edit each before continuing; single-pass long generations drift toward uniformity.
- **Regenerate rather than patch** when a paragraph reads templated — patching preserves the template's rhythm.
- Keep a **standing style guide** (extracted once from 3–5 of your best pieces, written as instructions: "Open with the claim", not "The author is direct") in the system prompt — style rules decay over long conversations when buried in early user messages; anchor them at system level.
- Require **[NEED: …] placeholders** instead of invented specifics; hallucinated numbers are both an integrity failure and a detectability failure (they read as "plausible-but-generic").

---

# Part VII. Edit-Time Humanization — The Craft of Rewriting by Hand

This is the heart of the field: the techniques a person applies to an existing draft. They are ordered by measured leverage. Practitioner studies report approximate detector-score movements per technique (structural rewriting 15–25%, burstiness injection 10–20%, specificity injection 10–15%, register mixing 5–10%, bookending 15–25%) — treat these as directional, not precise: scores fluctuate between scans, and every detector is different.

## 7.1 The master principle: structure beats substitution

The single most important finding across all the sources: **word-level edits do not change the statistics that matter; sentence- and structure-level edits do.** Swapping every adjective leaves the burstiness score unchanged, because rhythm lives in the skeleton. Edit at the sentence level; restructure paragraphs; only then polish words.

## 7.2 Tier 1 — Sentence rhythm (burstiness engineering)

**Diagnosis.** Read the draft and mark every sentence between 15 and 25 words. If most sentences are in that band, the text is metronomic.

**Target profile.**
- SD of sentence word counts > 8 (if you can't compute SD mentally, use two countable proxies: (a) *range floor* — longest minus shortest sentence ≥ 20 words, with at least one fragment ≤5 words AND at least one ≥25-word sentence that earns its length; (b) *mid-band cap* — fewer than half the sentences in the 10–20-word band).
- Never more than 3 consecutive sentences within 5 words of each other in length.
- Every 3–4 sentences, insert one sentence of ≤5 words. Just drop it. Like this.
- Both directions matter: a run of shorts without a long counterweight reads choppy, not punchy.

**Moves.**
1. **Split** a 35-word sentence at its natural hinge into a 12 + a 9, or into a 20 + a fragment.
2. **Fuse** two short declaratives into one sentence with a subordinate clause.
3. **Front-load an interruption:** "The result was obvious. Nobody wanted to say it."
4. **End a paragraph on a short sentence.** Humans do this constantly; models summarize.
5. **Read it aloud.** If every sentence takes roughly the same breath, burstiness is too low. (The read-aloud test is the cheapest instrument in this whole report.)

**Anti-pattern.** Do not fake it with random length jitter. Detectors and readers both notice *uniformity of variation* — mechanical alternation of long/short long/short is another metronome.

## 7.3 Tier 2 — Specificity injection (perplexity, honestly earned)

Specificity is the highest-leverage content edit: it raises perplexity for the right reason (memory, not randomness) and improves the writing simultaneously.

| Generic (low signal) | Specific (high signal) |
|---|---|
| "Research shows that…" | "A 2023 Stanford study of 91 TOEFL essays found 61.3% flagged…" |
| "some universities" | "the University of Waterloo" |
| "many experts argue" | "Turnitin's chief product officer says scores shouldn't be the sole basis" |
| "a significant increase" | "a 340% spike" |
| "several enterprise clients" | "four enterprise clients" |
| "in recent years" | "between 2023 and 2025" |
| "it depends on the context" | "it works for 500-word posts and breaks past 1,500" |

Rules of thumb:
- Every paragraph should contain at least one *checkable* particular: a name, a number, a date, a place, a quoted phrase, a firsthand observation.
- **Never invent specifics.** Fabricated citations and plausible-but-false numbers are the cardinal sin of AI drafting — and they are also stylistically detectable (they read as "decorated generic"). Mark gaps with `[NEED: …]`.
- Replace every "Research shows" with an actual study or delete the claim.

## 7.4 Tier 3 — Voice, stance, and hedging surgery

AI prose is relentlessly neutral: it hedges everything, asserts little, and ends motivational. Human writing commits.

- **Take a position.** "Honestly, this approach is kind of overrated." "I was skeptical until I saw the data." Even one sentence of genuine stance per section transforms the statistical and rhetorical profile.
- **Hedge selectively.** Cut *may, can help, tends to, potentially, in many cases* where the evidence warrants certainty; keep hedges only where uncertainty is real. Uniform hedging is itself a tell.
- **Delete throat-clearing and announcing sentences:** anything that only announces what comes next ("Before we dive in, let's consider…"). Cut it and start.
- **Kill the stock transitions.** *Furthermore, Moreover, Additionally, In conclusion, It is worth noting, Generally speaking, In many cases, It can be argued.* Replace with how you'd actually connect ideas — "But here's the thing." "Which brings up a problem." Or just start the next paragraph with no transition at all; humans do that constantly.
- **Use contractions naturally** (3–5 per paragraph where the register allows): *it's, you're, don't, we've*. Formal-instruction English trains them out of us; detectors and readers register their absence.
- **First person where earned.** "I tested this on three papers last week and two still got flagged" carries specificity no model produces unprompted.

## 7.5 Tier 4 — Structure and organization

- **Reorder, don't just rephrase.** Lead with the conclusion; move the strongest supporting point up; merge two paragraphs that merely sit adjacent; split a long paragraph at an unexpected place.
- **Vary paragraph length aggressively.** One-line paragraphs between two long ones. This changes document-level statistics more than any sentence edit.
- **Break the topic-sentence template.** Open paragraphs with a question, a specific detail, a subordinate clause, a fragment, a number.
- **Restructure across the piece:** if the AI produced introduction → three parallel sections → summary, invert one section, drop one, or reorganize by argument rather than taxonomy.
- **Change the shape of evidence:** convert a bulleted triad into prose, or a prose list into a two-item table — but *deliberately*, not as a mechanical pass.

## 7.6 Tier 5 — Lexical and punctuation hygiene (lower leverage, still worth doing)

- **Cut Latinate wrappers:** *utilize*→use, *facilitate*→help, *leverage*→use, *implement*→do, *commence*→start, *in order to*→to, *a majority of*→most.
- **Ban-list the tells** (Appendix A), but understand: lists rot. Banning *delve* while keeping *underscore* and *pivotal* is fighting 2024. Check density, not presence: ~3 flagged style words per 500 words, clustered, is a real signal; one is noise.
- **Prefer the concrete word over the abstract one** (the humanizer prompt in this repo says exactly this).
- **Punctuation:** reduce em-dash density to human levels (or vary the habit — some human writers love them; *variety across the piece* is the point), allow a colon or parenthesis where you'd naturally pause, don't tidy every comma splice away if your register tolerates it.
- **Numbers and units stay verbatim.** Humanization must never alter facts — this repo's prompt says "Every fact, number, unit, date, name and quotation must survive unchanged," and its metrics enforce it (Part XI).

## 7.7 Tier 6 — Imperfection, asides, and asymmetry

Models maintain parallelism; humans drift.

- **Asides and parentheses.** "— and this is the part nobody mentions —"
- **Minor digressions** that a human would make, then return from.
- **Rhetorical questions used sparingly** as *internal* turns (not as paragraph openers on repeat).
- **A sentence that contradicts the previous one**, properly resolved: "It sounds clean. It isn't."
- **Register shifts within a piece.** A colloquial phrase in an academic paragraph; a first-person observation after formal analysis; a blunt line after a hedged one. AI maintains perfectly consistent register; register variation is a strong human signal.

**Restraint required:** the goal is *plausible* unevenness. Deliberate typos, fake stutters, and sprinkled errors are a known failure mode — Turnitin segments text into overlapping windows, so a typo in sentence 3 doesn't change the statistics of sentences 4–50; meanwhile you look careless. Humanization should *never* degrade accuracy, clarity, or professionalism.

## 7.8 The workflow that actually scales

Synthesizing the practitioner guides into a repeatable pass structure for a ~1,500-word draft (≈45–70 minutes of human work):

1. **Read once, no editing.** Mark paragraphs that sound like Wikipedia or a press release.
2. **Structural pass (highest leverage).** Reorder, merge, split, rewrite openings, vary paragraph lengths. ~20–30 min.
3. **Rhythm pass.** Enforce the range floor and mid-band cap; insert fragments; end paragraphs short. Read aloud a sample. ~10 min.
4. **Specificity pass.** Replace every generic claim with a name/number/date or delete it; add one firsthand observation per section. ~15–25 min.
5. **Voice pass.** Kill stock transitions; cut hedging; add stance; contractions; asides. ~10 min.
6. **Fact-integrity pass.** Diff numbers, names, dates, quotes against the source. *Non-negotiable.*
7. **Optional detector check** (Part X) — as a *diagnostic*, targeted at sections, never as the objective. Test the detector your actual audience uses; expect score fluctuation between runs; aim for margin, not zero.
8. **Bookend check.** If the intro/conclusion weren't yours, rewrite them now.

Reported trajectory for a careful editor: 95% → 20–35% after structural + specificity passes → 5–15% after targeted cleanup. The residual is the irreducible overlap between careful human prose and machine prose (Part V) — and at that point, the writing is simply *better*, whatever the score says.

## 7.9 When human editing is not enough — and when it should be

| Situation | Recommendation |
|---|---|
| One important essay/paper | Manual rewriting: highest quality, full control |
| Regular content production | Automated structural pipeline + human pass |
| First drafts | Prompt engineering (Section VI) |
| High-stakes (thesis, publication) | Prompt engineering + manual rewriting + disclosure per policy |
| Bulk content | Pipeline + quick human QA |
| Text that is *already human* but flagged | Raise specificity and rhythm variance (helps the ESL/careful-writer case) |
| Prohibited-AI-use concealment | **Out of scope of this report** — see Part XII |

---

# Part VIII. Automated Humanization Pipelines — Paraphrasers, Reconstructors, and Models

## 8.1 The tool spectrum

1. **Synonym-substitution paraphrasers** (QuillBot-class, spinners): swap words, occasionally reorder phrases. *Do not change* sentence-length distributions or underlying perplexity structure. RAID: synonym swaps move metric detectors but leave the structural profile; Weber-Wulff: paraphrased text still detected ~50% of the time; Turnitin's bypasser mode explicitly targets their artifacts (unnatural synonyms, grammatical inconsistencies).
2. **Neural paraphrasers (one pass):** DIPPER-class models with lexical/order diversity controls. Meaningful movement (Sadasivan: AUROC 96.5→25.2 for DetectGPT with a T5 paraphraser), but detectors retrain on their output; DIPPER itself leaves its own signature — two-sided evaluation (arXiv 2610.18151) shows paraphrasing can push *human* text toward "AI-like" at fixed thresholds, raising false positives.
3. **Full semantic reconstruction ("humanizers"):** read the meaning, write entirely new sentences — different structures, vocabulary patterns, priors. The only automated class that reliably moves *both* perplexity and burstiness. Best implementations: input analysis (profile perplexity/burstiness/entropy against AI/human baselines) → targeted rewriting where the profile is most machine-like → stochastic variation (controlled randomness so the output isn't a deterministic, fingerprintable transform) → audit-revise loop for residual patterns.
4. **Cross-model chains:** model B rewrites model A (Section 5.3) — the informal cross-model theorem in action. Diminishing returns past ~2 passes; meaning drift accumulates, so every pass needs a fact check.
5. **Dedicated small humanizer models:** fine-tuned 4B–12B models whose entire training objective is "rewrite this draft so it reads like a person wrote it, keeping every fact" — the class this repository ships (Open Humanizer 4B, GoHumanize 4B, Original Humanizer 12B presets for Ollama). Their advantages: local, private, purpose-built prompt formats, and decoding guards designed for the task (Part XI).

## 8.2 What the best pipelines do (engineering pattern)

Synthesizing the open-source `humanize` skill (nine levers from the detection literature), commercial humanizer documentation, and this repo:

**Levers:**
1. *Perplexity injection* — replace high-probability token sequences with lower-probability but semantically equivalent choices (not random synonyms: reasonable second/third choices a person might have made).
2. *Burstiness enforcement* — split/fuse sentences; enforce range floor and mid-band cap.
3. *Hedge surgery* — normalize epistemic hedging to human-selective patterns.
4. *Structural flattening removal* — break template symmetry, parallel triads, forced closure.
5. *Specificity insertion* — where the draft says "several/some/various", require concreteness (or flag `[NEED]` — never invent).
6. *Voice and register* — inject stance, contractions, controlled register shifts.
7. *AI-transition removal* — delete formulaic connectives.
8. *Punctuation normalization* — em-dash/colon/comma habits to human baselines.
9. *RLHF-voice strip* — remove the "helpful assistant" cadence: motivational closers, "In today's world", symmetric balance.
10. *Audit-revise loop* — rescan output for residual patterns; iterate until profile is in range or a budget is hit.

**Guard rails (critical):**
- **Fact preservation** — numbers/dates/names/quotes must survive; verify by diff (this repo's `fact_recall` metric).
- **Copy control** — if the rewrite copies too much of the draft (n-gram overlap above threshold), resample with a copy penalty (this repo's adaptive anti-copy, Section XI).
- **Language stability** — detect language drift between draft and output; resample.
- **Markdown/structure preservation** — headings, code fences, tables, links pass through verbatim; prose rewritten block-by-block.
- **Quality gates** — semantic similarity floor, length-ratio band, no orphaned pronouns, no dropped sign-offs/subject lines (email domain).

## 8.3 Anti-patterns in commercial humanizers

- **Meaning drift and fact corruption.** Paraphrasing can silently alter details ("nearly 24%" → "exactly a quarter"; `$34 → $30` becomes `$36 → $32`). *Always* fact-check after any automated pass.
- **Tonal inconsistency across sections** when a long document is processed in one shot — humanize section-by-section, then read the whole for voice.
- **Quality/destructiveness trade.** Aggressive modes dull meaning; DIPPER-class rewrites lost 23 of 100 verified claims in one forensic panel while removing watermarks perfectly. "Undetectable" and "faithful" pull against each other — the pipeline must be *evaluated on both* (Part X).
- **Deterministic fingerprints.** A fixed humanizer with fixed settings becomes its own detectable class (detectors train on its output). Stochastic variation, cross-model routing, and human passes counter this.
- **Guarantees.** No tool can promise a permanent 100% pass rate; anyone selling certainty is selling it against a moving target. Treat all scores as "in testing, on current detectors."

---

# Part IX. Watermarks and How They Interact with Humanization

## 9.1 How text watermarking works

Unlike detectors, watermarks are planted *at generation time* by a cooperating provider:

1. **Green/red list schemes (KGW-style, Kirchenbauer et al., 2023).** A keyed pseudorandom hash of preceding tokens partitions the vocabulary into a "green list" and a "red list"; the sampler nudges logits toward green tokens. Detection = statistical test that the text contains more green tokens than chance.
2. **Unigram / hash-based variants** and **provable-robust** schemes trade subtlety for guarantees.
3. **SynthID-Text (Dathathri et al., *Nature* 2024).** Tournament sampling: candidate tokens are scored by keyed pseudorandom g-functions across multiple layers; the highest-scoring candidate wins. Detection recomputes g-values and tests whether the mean exceeds chance — with three states: WATERMARKED / NOT_WATERMARKED / UNCERTAIN. Google reports robustness to cropping, word changes, and mild paraphrase; it is deployed in production (Gemini).
4. **OpenAI textGrain (Oct 2026).** OpenAI's own scheme: opt-in via API, rolling out for eligible ChatGPT/Codex text in the EU; OpenAI itself warns heavy paraphrasing or translation can make the mark undetectable. (A 2024 predecessor was shelved over translation-rewrite weakness and disparate impact on non-native writers.)

Watermarks are the only detection family with a *provenance* story — but they require the generator's cooperation, a key, and enough text: detection power scales with token count and entropy (≈0.3 TPR @1% FPR at 50 tokens; weak on factual/code passages where there is no sampling freedom; Anthropic states its mark is sparser on factual text).

## 9.2 Robustness: the experimental record

The empirical picture through 2026 is consistent — **watermarks survive surface edits and die under semantic rewriting**:

- **Sadasivan et al. (2023):** recursive paraphrasing dropped soft-watermark TPR@1%FPR from 99.3% → 9.7% over five rounds on 300-token passages; two rounds <50%.
- **Kirchenbauer et al. (ICLR 2024), "On the Reliability of Watermarks":** stress-tested green-list schemes against human rewriting, LLM paraphrasing, and dilution into longer human documents — all degrade detection; watermarks are reliable only in narrower conditions than originally advertised.
- **WaterPark (EMNLP 2025 Findings):** 10 watermark methods × 12 attack types × 3 models. SynthID TPR 0.998 (clean) → **0.498** under moderate paraphrase → **0.232** under translation; a single ChatGPT paraphrase pass pushed *every* tested method below 30% detection.
- **ETH Zurich SRI Lab (Jovanović, Gloaguen, Vechev, 2024):** watermark-stealing — black-box queries to learn the watermark, then forge or scrub. Scrubbing SynthID-Text exceeded **90%** success (near 100% with stealing assistance); tournament sampling, a security feature, made g-values *more* sensitive to rewrites than simpler schemes (spoofing success actually dropped to 4–9% by default, but rose with query budget).
- **Forensic-readiness evaluation (arXiv 2607.16010, 2026):** against Daubert/NIST criteria — KGW: 100% of detectable texts lost the mark under meaning-preserving paraphrase; Unigram: 100%; SynthID: **98.3%**. Baseline false *negative* rates were already 70–83% in their setup; SynthID flagged 5.4% of paraphrased human controls (including a plain typing-test sentence) and 80% of pristine output landed in the UNCERTAIN band. None of the three schemes satisfied more than two of five Daubert factors.
- **Independent replication (Opace, 2026):** 40 paraphrase rewrites (Qwen3-4B, T5) removed detection in **0 of 40** cases while preserving meaning (median embedding similarity 0.9788); a deterministic length-preserving rewrite (92-entry synonym table + sentence reversal) was detected 36/36 — the watermark lives in *token sequences*, so anything that replaces 4-grams (median retention fell to 8.9%) kills it, while anything that preserves them (synonym swaps, reordering) keeps it alive. Translation round-trips removed ~62–63% of signal but not enough to cross thresholds; full paraphrase removed ~94.5% while a fact-check panel credited 100/100 claims.
- **Vaporizer (arXiv 2605.07481, 2026):** systematic attacks on KGW/Unigram/SynthID; Pegasus paraphrase most effective (14–23% success against provable-robust schemes); grammar-error rates explode (+797–1000%) for naive attacks — the quality/detectability trade again.

**Net summary:** paraphrase-based scrubbing of watermarks is a solved attack against current schemes *for sufficiently long, meaning-preserved rewrites* — at the cost of measurable fidelity risk. Watermarks remain valuable for *unchanged* text (provenance, moderation, platform policy) and weak as forensic evidence for edited text.

## 9.3 Strategic implications

- **For detector builders:** watermark + stylometric classifier + process evidence (draft history, logs) is the only defensible stack; each alone fails in a documented way.
- **For humanizer builders:** assume watermark presence is *possible* on output from cooperating providers; only full semantic reconstruction (retaining <10% of original 5-grams) reliably clears marks — which is exactly what a faithful humanizer must balance against fact preservation.
- **For institutions:** watermark evidence must meet forensic standards it currently does not satisfy; treat it as one signal among several, never as a verdict (Part XII).

---

# Part X. Measurement — How to Know When Text Is Humanized

A humanization system without measurement is decoration. This part defines a measurement stack that does **not** depend on any third-party detector score — because scores are noisy, fluctuate between runs, differ across tools, and change as vendors retrain. (This repo's own `textmetrics.py` documents the same philosophy: "没有任何检测器分数参与" — no detector score participates; all metrics are 0–1, higher = more like the draft.)

## 10.1 Layer 1 — Structural statistics (cheap, deterministic)

| Metric | Definition | Target direction |
|---|---|---|
| Sentence-length SD / CV | `σ_L`, `σ_L/μ_L` over sentences | ↑ toward human range (SD > 8; CV ≈ 0.45–0.7) |
| Range floor | `max_len − min_len` | ≥ 20 words; ≥1 fragment ≤5; ≥1 ≥25 |
| Mid-band cap | share of sentences in 10–20 words | < 50% |
| Burstiness index `B` | `(σ−μ)/(σ+μ)` | toward 0.6–1.2 band |
| Paragraph-length variance | SD of paragraph word counts | ↑ |
| Transition density | count of stock connectives / 1,000 words | ↓ toward human baseline |
| Register/sentence-opener repetition | repeated openers | human writers *repeat* openers more than models — context-dependent |
| Punctuation profile | em-dash/semicolon/colon/comma rates per 1,000 | toward genre baseline |
| Lexical richness | TTR / MATTR / hapax rate (length-matched!) | ↑; must compare matched lengths |
| Tell-word density | flagged style words per 500 words | < ~3 clustered; track by era, not by fixed list |

## 10.2 Layer 2 — Model-based statistics (perplexity family)

- **Perplexity / mean surprisal** under a *declared* probe model (always report which model: GPT-2, LLaMA, etc.). Direction: ↑ toward human baseline.
- **Per-sentence surprisal variance** (a direct burstiness-at-token-level measure): ↑.
- **Rank histogram** (GLTR-style: % tokens in top-10 / 11–100 / 101–1000 / >1000): shift mass out of the top-10 band.
- **Observer/performer ratio (Binoculars-style):** normalized against a baseline to remove prompt sensitivity.
- **Curvature score (DetectGPT-style):** machine text sits on probability peaks; after humanization, curvature should flatten.

Caveats to document in any report: scores are probe-relative; absolute values are not comparable across tools; a higher perplexity score is *not* better writing (garbage scores highest).

## 10.3 Layer 3 — Fidelity and safety (the constraints that override all others)

Humanization that corrupts content is a failure regardless of style metrics. This repo's `textmetrics.py` is an unusually rigorous example — a "hard ruler" (硬量尺) whose metrics all run 0–1 with explicit direction:

- **`copy_rate` / `copy_5gram`** — output-side 5-gram overlap with the draft, computed *both directions* with draft-side coverage so padding can't dilute it (`draft_coverage`: fraction of draft grams hit by output; `verbatim_draft`: fraction of draft sentences reproduced whole). Copy = max(output-copy, draft-copied, two-way sentence reproduction). Guards against "copy everything + add filler" cheats.
- **`fact_recall`** — recall of numbers, emails, URLs, ALL-CAPS acronyms must stay ≈1.0 (this is the metric that makes "every fact survives" enforceable).
- **`coverage` / `order_agree` / structure scores** — how much of the draft's content survived, how sentences mapped one-to-one vs. split/merged, so deleting sentences can't masquerade as "deep rewriting."
- **`lcs_content`** — ordered common subsequence of content tokens as an identity fallback against token reordering tricks.
- **`format_recall`** — subject lines, salutations, sign-off blocks measured separately (stripped pairwise so formatting survival doesn't pollute prose metrics).
- **Degenerate-output detection** — repeated sentences, single-sentence output, unparseable segmentation → flagged, worst-case structure readings.
- **Language-drift detection** — parallel CJK character-grams and English word tokens computed *simultaneously* so mixed-language outputs don't game the language check.

Any serious humanization evaluation needs this layer. **Detector score without fact-recall is a vanity metric.**

## 10.4 Layer 4 — External and human evaluation

- **Detector panels, not detector scores.** Run 2–3 different-family detectors (one classifier, one metric-based, one commercial) and report the *range*, at the operating point your audience's tool uses. Expect run-to-run fluctuation; test 3×. Never quote a single number as ground truth.
- **Blind human ratings.** The gold standard: raters judge *quality, immersion, and perceived provenance* without labels. Remember the Villanova result: humans are at chance on provenance and biased by labels — so human evaluation should target *quality and specificity*, not "does this sound AI?"
- **A/B against a human-written gold set** in the same genre: your humanized text should be statistically closer to the gold set than the raw AI draft was (measure distance over the feature vector of Section 2.2).
- **Adversarial self-test:** run the *same* pipeline on genuinely human text and confirm it doesn't push human text toward "AI-like" (the two-sided failure of Section 4.6). A humanizer that flags humans when used as a detector would be broken; a humanization *metric* that penalizes authentic human text is equally broken.

## 10.5 Reporting template

```
text: <id, genre, word count, source (human / AI / mixed)>
probe models: <declared>
structural: SD=… CV=… range=… midband=… B=… transitions/1k=…
perplexity: PPL=… (probe), surprisal-var=…, rank-top10=…
fidelity: fact_recall=… copy=… coverage=… format_recall=… drift=…
external: <detector family> at <FPR operating point>: range across 3 runs
human: quality=… specificity=… (n=…, blind)
verdict: <profile improved? facts intact? — both required>
```

---

# Part XI. Engineering Blueprint — Designing a Humanizer System (Lessons from This Repository)

This repository (`ai-humanizer` — Feather's local writing editor for Apple Silicon, streaming rewrites through Ollama) and the upstream `humanizer-local-model` codebase it derives from are a rare example of a *research-grounded production humanizer*. The design decisions visible in the source map directly onto this report's findings. This part extracts them as a general blueprint.

## 11.1 Architecture: purpose-built rewrite models, local and private

- **Model class:** small (4B–12B) models fine-tuned on paired (AI draft → human rewrite) data, served through Ollama/llama-server/MLX on-device. Rationale: privacy (drafts never leave the machine), cost, and *objective alignment* — the model's entire training target is the humanization task, unlike a general assistant asked to "sound human."
- **Prompt format as a single source of truth:** `humanizer/promptfmt.py` exists because "the base model only recognizes the format it was trained on; one newline off and it breaks." Both training and inference import the same `INSTR`/`SEP`, making drift physically impossible. The file even documents an empirical finding: after training, the ~70-token instruction was largely redundant (swapping it for nonsense changed little) — the separator `### Rewritten:` was the real trigger — so the instruction was folded into the weights to save tokens and eliminate a whole class of prompt/train mismatch bugs. **Lesson: the humanizer's prompt is part of the model contract; version it, test it byte-for-byte, and never duplicate it.**
- **Decoding is specified, not defaulted:** `SAMPLING = {temperature: 1.0, top_p: 0.95, top_k: 0, min_p: 0, repeat_penalty: 1.0}` — every key set deliberately because llama-server defaults (top_k 40, min_p 0.05) differ from the evaluated configuration. This matches Part VI.3: *the sampler is a humanization parameter*.
- **Budget-aware context:** the app budgets context from RAM, weight size, and model metadata; drafts that fit are sent whole; oversized drafts are grouped into resumable sections; short/length-limited rewrites retry once; interrupted streams can never be recorded as completed results.

## 11.2 The rewrite contract (the prompt is the spec)

The canonical instruction (`hz.py::INSTR`) is a masterclass in aligning with this report's levers:

```
Rewrite the text below so it reads like a person wrote it, not a language model.

Reorganize it as you see fit. Vary sentence length on purpose. Cut hedging,
throat-clearing, and any sentence that only announces what comes next.
Prefer the concrete word over the abstract one. It is fine to sound uneven.

Every fact, number, unit, date, name and quotation must survive unchanged.
```

Mapped to levers: *reorganize* → Tier 4 structure; *vary sentence length* → Tier 2 burstiness; *cut hedging/throat-clearing* → Tier 3 voice; *concrete over abstract* → Tier 3 specificity; *"it is fine to sound uneven"* → Tier 6 asymmetry (permission to break parallelism is a real instruction — models otherwise default to tidiness); *facts survive unchanged* → the fidelity constraint that overrides everything.

## 11.3 Anti-copy: the problem nobody's blog mentions

A rewrite model trained on human rewrites can simply **copy the draft** — especially for text that already looks human (which is most drafts). Copying is a failure on all three goals: no quality gain, no voice gain, and verbatim reuse is trivially detectable by retrieval-style checks and by any n-gram overlap test.

This repo's solution (`humanize.py` + `copy_rate.py` + server-side `copy_penalty`):

1. Compute `copy_rate(draft, output)` — 5-gram overlap (English) / ~6-char grams (Chinese), combined with whole-sentence reproduction so reordering can't hide copying.
2. If `copy > thr` (default **0.35**), **resample once with a NoCopy logits penalty** (default penalty 2.0, copy_n=5) that penalizes tokens continuing the draft's n-grams — with **digits exempt**, so numbers and dates survive the penalty (a subtle but crucial detail: anti-copy must not fight fact-preservation).
3. Record whether the penalty fired (`resampled_with_penalty`) as telemetry.

**The deeper metric insight** is in `textmetrics.py`, hardened through two audits (including a red-team where a subagent constructed adversarial samples). The failures it documents are a curriculum for anyone building metrics:

- *Whole-sentence copying with reordered sentences* → order-aware matching, not bag-of-grams.
- *Diluting output-side overlap by appending filler* → measure **both directions**: `draft_coverage` (what fraction of the draft appears in the output) and `verbatim_draft`, taking the max so padding can't lower the score.
- *Deleting content to look like a deep rewrite* → `coverage`, `order_agree`, `one_to_one`, and `fact_recall` computed only over matched sentences, plus `lcs_content` as an identity fallback.
- *Stopwords inflating similarity* → negations and quantifiers (`no not nor all any most only same such few more none`) were moved *out* of the stopword list because they carry semantic polarity and scope.
- *CJK blindness* → simultaneous word-level English grams and character-level Chinese grams; mixed-language outputs can't game the language check (`language_drift` retries generation when detected).
- *Degenerate outputs* (repeated sentence, single sentence, unparseable segmentation) → flagged with worst-case readings rather than silently scored.

## 11.4 Structure preservation: the markdown guard — and its honest trade-off

`markdown_guard.py` solves a real conflict: the model was trained on human prose that rarely contains ATX headings, so it *drops headings* on rewrite — but headings are also useful structure. The guard splits the draft at heading lines, code fences, and list items; rewrites each prose block independently (blocks < 6 words pass through untouched — too little context to rewrite safely); reinserts structure verbatim in order.

Its docstring states the trade-off with unusual honesty: *"each section is rewritten without seeing the others (less cross-section flow), and a document full of headings keeps a strong AI-looking skeleton, so expect a lower pass rate on detectors than the default mode."* **Lesson: every humanization feature trades against another; document the trade-off where the user will see it.**

## 11.5 Quality gates end-to-end

The pipeline's full gate list, as implemented:

1. Prompt built only from `promptfmt` (byte-for-byte training format).
2. Generation with fixed, evaluated sampling parameters; `max_tokens = clamp(words × 2.2 + 200, 700, …)`; stop only on EOS/quad-newline — **never** on `###`, which would truncate legitimate output (documented: bare `###` appears in 1.1–2.4% of AI drafts).
3. **Language-drift gate** → resample (up to `LANG_RETRIES`).
4. **Copy gate** (`thr=0.35`) → one NoCopy-penalized resample.
5. **Fact gates** (from `hz_text.py`): `missing_numbers`, `added_numbers`, `missing_urls` — numbers must match in both directions (a rewrite that *adds* precision — "nearly 24%" → "exactly 24.0%" — is a fact corruption too).
6. **Structural gates:** `stray_markup` (HTML leaking into prose), truncation detection, repetition detection (`_has_repeat`), per-piece stats (`--json`: copy rate, missing numbers, retried, seconds).
7. Optional markdown-guard path for `.md` inputs; `.docx` support preserves document structure through `python-docx`.

## 11.6 Generalized blueprint (for anyone building this)

```
Input draft
  → segment (structure-aware: headings/fences/lists/format blocks)
  → per-block rewrite via purpose-trained model
       prompt = versioned contract (train == inference, byte-for-byte)
       sampling = fixed, evaluated parameters (temperature/top_p are levers)
       gates: language drift → resample
              copy > threshold → n-gram-penalized resample (digits exempt)
  → fact diff (numbers/URLs/names/quotes: missing AND added must be ~0)
  → structural reinsertion (verbatim)
  → metrics report (structural + fidelity; detector scores optional, never authoritative)
  → human review (the loop that catches what gates can't)
```

Design principles distilled: **(1)** fidelity gates outrank style metrics; **(2)** measure both directions of any similarity; **(3)** stochastic variation beats deterministic transforms; **(4)** the sampler is part of the product; **(5)** keep everything local when drafts are sensitive; **(6)** expose telemetry (retries, penalties fired) so failures are debuggable; **(7)** document trade-offs honestly.

---

# Part XII. Ethics, Law, and Policy — The Responsible Practice of Humanization

## 12.1 The harm landscape

The field contains several distinct harms, and honest analysis must keep them separate:

1. **Wrongful accusation.** The most documented harm: non-native writers (61% false-positive rate; Liang et al. 2023), students punished for Grammarly use, students with autism flagged for their natural style, ombudsman cases upheld against universities, lawsuits, lost scholarships, visa risk, mental-health impacts (USA Today 2025; NBC News 2026; HEPI 2026). Institutions responding by dropping detectors (Waterloo, Curtin, UCLA, UCSD) or redesigning assessment (MIT Sloan) are correcting this harm.
2. **Undisclosed AI use where disclosure is required.** Humanization techniques used to conceal policy-violating assistance — the classic "AI bypasser" scenario. Turnitin's bypasser mode and institutional suspicion of humanizers target this.
3. **Quality and integrity erosion.** Fabricated citations, invented numbers, and fact drift introduced by aggressive rewriting — harms to *readers*, independent of detection.
4. **Homogenization of language.** Kobak et al.'s finding that ≥13.5% of 2024 abstracts carry AI vocabulary signals, and the Max Planck finding that these words are entering unscripted speech, means machine style is colonizing human style — the deeper reason "human" prose increasingly looks machine-like to detectors.
5. **Evasion arms-race externalities.** As shown in Part IV.6, stronger detection pressure → stronger evasion → detectors calibrated tighter → *more* innocent writers flagged. Both sides of the race tax the innocent.

## 12.2 A principled framework

Several bright lines follow from the literature:

- **Humanization of *your own* work is editing.** Rewriting for clarity, rhythm, specificity, and voice — including with AI assistance — is legitimate writing practice under most policies, *provided the use is disclosed where required and the ideas/evidence are yours*. Policy increasingly distinguishes *process* (how ideas were developed) from *surface* (how sentences were formed).
- **Measurement of style is not proof of authorship.** No detector output, watermark, or stylometric score establishes who wrote a text; the theoretical (Part V) and empirical (Part IV) cases are settled. Any high-stakes decision must rest on process evidence: drafts, logs, outlines, oral defense, prompt histories. The standard of proof in academic integrity is "clear and convincing" / "balance of probabilities" carried by the institution — a probability score alone cannot meet it, and Cornell, Waterloo, UCSD and others now say so explicitly.
- **Disclosure regimes beat detection regimes.** Asking students to submit prompts/chat logs/reflections, or requiring disclosure of tools used (name, version, URL, description of use), produces evidence without false accusations. Where AI use is permitted with disclosure, the humanization question mostly dissolves: the text is judged on merit and the process is on record.
- **Assessment redesign is the durable answer.** Process-based assessment, staged submissions, oral defenses, in-class writing, and AI-literacy education address the actual problem (learning) that detectors only proxy. "If it's an unsupervised assessment, don't bother trying to ban AI — and don't bother trying to prove AI was used" (Tricia Bertram Gallant, UC San Diego).
- **Build fidelity and honesty into the tool.** A humanizer must never fabricate specifics to increase perplexity; fact-recall gates (Part X) are an *ethical* feature, not just a quality one. `[NEED: …]` placeholders instead of invented numbers.
- **Target the reader's interest.** Quality humanization — cutting throat-clearing, adding specifics, varying rhythm — benefits readers under any policy regime. That alignment is the strongest justification for the craft in Part VII.

## 12.3 Policy recommendations (stakeholder-specific)

**For institutions:**
1. Never use detection scores as sole evidence; require corroboration and give students the right to respond with evidence (drafts count in *their* favor, not against — absence of drafts proves nothing).
2. Audit any detector for ESL/disability disparate impact before deployment, at the operating point you will actually use (FPR ≤1%), using your own student corpus — not vendor benchmarks.
3. Prefer disclosure + process assessment + oral verification over surveillance; publish clear, tool-specific policies (is Grammarly fine? is brainstorming fine? what must be disclosed?).
4. Train faculty that detector scores are probabilistic, segment-based, unreliable under ~300 words, and *not* comparable across tools.

**For tool builders:**
1. Optimize quality and fidelity first; treat detector scores as a diagnostic, never a guarantee, and never market permanence.
2. Ship fact-preservation telemetry and human-review loops by default (Part XI).
3. Keep sensitive drafts local (this repo's core design) — humanization workflows handle unpublished, personal, and pre-release material.
4. Document limitations, including the two-sided failure mode: publish how your tool behaves on *authentic human text*.

**For individual writers:**
1. Humanize to *improve* the writing — specificity, rhythm, stance — not to hit a number.
2. Keep process evidence (version history, notes, sources) — the only reliable defense against a false flag.
3. Disclose AI assistance where policy asks for it; the reputational cost of disclosure is far lower than an integrity case.
4. Know your audience's actual rules; a technique that is fine for a blog may violate a journal's or school's policy.

**For researchers:**
1. Report TPR at fixed FPR, with probe models and operating points declared; never headline accuracy alone.
2. Run two-sided evaluations (attack the human class too) — arXiv 2610.18151 shows single-sided results are systematically misleading.
3. Publish cross-model, cross-domain, and non-native-writer slices; in-distribution numbers mislead.
4. Study *quality* and *fact fidelity* of humanization alongside detectability — the field over-indexes on the latter.

---

# Part XIII. Playbooks — Humanization by Use Case

## 13.1 Academic writing (essays, theses, papers)

**Context:** detectors deployed at scale; ESL bias documented; disclosure policies vary. **Priority: fidelity + process evidence + disclosure compliance.**

1. Draft arguments and evidence yourself (the "human sandwich": your intro/conclusion, your citations, your data).
2. Use AI only for permitted stages (brainstorming, outlining, line-editing *your* prose), per syllabus policy; log what you used.
3. If line-editing with AI: run structural passes (7.5), keep every citation verbatim, diff all numbers, restore your own voice in the discussion sections.
4. Keep drafts/version history in a tool that saves them (Google Docs history, git, Word track changes) — your defense if flagged.
5. If flagged: request the segment-level evidence, present drafts and oral demonstration of understanding; institutions increasingly require corroboration beyond scores.
6. Never run the final text through aggressive third-party "undetectable" services — fact corruption risk and policy risk both peak there.

## 13.2 Professional content (marketing, blog, docs, newsletters)

**Context:** no detector in charge; readers and brand voice in charge. **Priority: voice consistency + specificity + readability.**

1. Extract a style guide once from 3–5 of your best pieces (Section 6.2B–C); keep it in the system prompt.
2. Enforce brand rhythm: sentence-length band, opener habits, banned list (yours, not the internet's), evidence style (numbers, customer names, quotes).
3. Generation-time constraints first (Section 6.2C); edit-time passes for the three S's: **sentence rhythm, specificity, stance**.
4. QA with the measurement stack (Part X) — structural stats + fact recall — not with detectors.
5. For SEO bulk content: section-by-section processing, human pass per piece, anti-fact-drift gates, and accept that thin, templated content *should* read thin — the fix is substance, not camouflage.

## 13.3 Email and messaging

**Context:** short texts (<300 words) are below most detectors' reliable range; the risk is sounding like a mail-merge. **Priority: naturalness + correct details.**

1. Preserve format blocks exactly: subject line, greeting, sign-off, signature (this repo strips and measures them pairwise — `format_recall`).
2. Keep specifics verbatim: names, dates, amounts, URLs (`missing_numbers`/`added_numbers` gates).
3. Humanize tone: contractions, direct ask in the first two sentences, no throat-clearing, no "I hope this email finds you well" templates.
4. Short messages: prefer human editing over model rewriting — the model's overhead exceeds the text length.

## 13.4 Technical and scientific writing

**Context:** low-perplexity genre by nature (fixed terminology); detectors over-flag it (formal register overlaps machine register). **Priority: accuracy above all; rhythm variation within genre norms.**

1. Never humanize around numbers, units, equations, code, or citations — shield them (this repo's markdown/code-fence guard and digit-exempt copy penalty exist for this).
2. Vary *sentence* rhythm and *connective* choice without touching terminology: split long method sentences, replace "Furthermore/Moreover" with direct logical links, add one sentence of authorial assessment per section ("this is the trade-off that matters").
3. Add genuine interpretive voice — the part AI can't fake: what surprised you, what you'd check next.
4. Read-aloud test on the abstract and discussion; leave the methods deliberately precise.

## 13.5 Creative writing

**Context:** readers at chance on provenance (Villanova study) but AI-literate readers spot tells (em dashes, "not just X"). **Priority: voice, asymmetry, surprise.**

1. The model will smooth your rough edges — restore them deliberately: uneven paragraph lengths, non-parallel structure, withheld information, an image that doesn't resolve.
2. State less: AI versions "state their themes explicitly rather than allowing readers to infer" (Weisberg). Cut the explaining.
3. Specific sensory detail over atmospheric abstraction; one true oddity per scene.
4. Structural risk: change point-of-view handling, timeline, or ending shape — anything that requires *choices across the whole*, where the model's local optimization shows.

## 13.6 When the text is already human but gets flagged

The corrective for the Liang-et-al. false-positive population:

1. Raise specificity (names, numbers, dates) — the strongest single move.
2. Increase sentence-length variance (fragments + long sentences).
3. Break formulaic connectives you were taught to use ("Moreover," "In conclusion") — formal ESL instruction is itself a detector target.
4. Vary paragraph lengths; add one first-person observation.
5. Do **not** add errors or meaningless oddities — accuracy and professionalism come first.
6. If an accusation follows, escalate with process evidence; the research record (and institutional policy at an expanding list of universities) is on your side.

---

# Part XIV. Open Problems and Future Directions

1. **Measuring `TV(M, H)` in practice.** The impossibility theorem's key quantity is never estimated directly in deployed systems. Developing practical, calibrated estimators of distributional distance for text (with confidence intervals, per genre) would let detectors and policies state honest ceilings.
2. **Two-sided evaluation as standard.** Almost all published evaluations attack the machine class only. arXiv 2610.18151 shows why that misleads: attacks push human text toward "AI-like," so apparent robustness gains are artifacts. Benchmarks should require attacked-human slices by default (RAID partially does; most vendor reports don't).
3. **Quality–detectability Pareto frontiers.** No study yet publishes a proper frontier: for a humanization method, what fact-fidelity and human-rated quality is achievable at each detection rate? Part X's measurement stack is a proposal for how to build one.
4. **Non-native and code-switched writing as first-class targets.** Detectors and humanizers are both calibrated mostly on native English prose. Humanization *for equity* (helping flagged genuine writers) is an underexplored product direction distinct from evasion.
5. **Cross-lingual humanization.** Most research is English-only; burstiness/lexical-richness findings need replication per language (stylometry shows function-word lists don't transfer). CJK, agglutinative, and low-resource languages have essentially no public benchmarks.
6. **Watermark forensics under legal standards.** The Daubert/NIST critique (2026) is a starting point; nobody has tested watermark evidence in actual proceedings, and standards for disclosure of keys, detectors, and error rates are undefined.
7. **Process-based authorship evidence.** Draft histories, keystroke logs, and prompt transcripts are the realistic alternative to text classification — but they raise privacy questions and can be forged (AI can generate fake histories). Research on trustworthy provenance (signed edit logs, local attestation) is nascent.
8. **The homogenization feedback loop.** Humans are acquiring machine vocabulary (Max Planck finding); as human text drifts toward machine text, `TV(M,H)` shrinks *without anyone humanizing anything*. Longitudinal studies of this drift — and its effect on detector calibration — are needed.
9. **Humanizer-specific detection.** Deterministic commercial humanizers create a new machine class; the three-way taxonomy (human / AI / AI-rephrased) in the Nature *Scientific Reports* study is the right frame, and detection of *rewrites* will matter more than detection of raw generations as pipelines proliferate.
10. **Alignment of RLHF with human taste.** Juzek & Ward's finding that raters prefer formal/authoritative prose suggests the root cause of tell-words is fixable: preference data that rewards plainness, stance, and economy could produce models whose *default* output needs less humanization. That is the upstream solution to this entire report's problem.

---

# Appendix A. The Lexical Tells Compendium

**Use as a density checklist, not a ban-list.** Words are ordinary English; *clusters* are the signal. The list ages fast (tell eras: 2023 → mid-2024 → 2025+); verify against current corpus data before hard-coding anything.

### A.1 Tier 1 — high-signal when clustered (measured excess frequencies, Kobak et al. 2024/2025 unless noted)

| Word/phrase | Measured 2024 excess vs. pre-ChatGPT trend |
|---|---|
| delve / delves | ~28× (r = 25.2) |
| underscores | ~14× (r = 9.1) |
| showcasing | ~11× (r = 9.2) |
| meticulous | 34.7× odds of appearing in a sentence (AI-conf reviews study) |
| intricate | 11.2× (same study) |
| commendable | 9.8× (same study) |
| tapestry (esp. "rich tapestry") | era-defining tell (2023–24) |
| testament ("stands as a testament to") | era-defining tell |
| pivotal | carries heavy detector weight (TextPulse stylometry) |
| foster / fostering, align with, leverage | mid-2024 era |
| emphasize/enhance/highlight (2025 era) | surviving tells as of 2025+ |

### A.2 Tier 2 — formulaic transitions and frames

`Furthermore` · `Moreover` · `Additionally` (esp. sentence-initial) · `In conclusion` · `In summary` · `It is important to note` · `It is worth noting` · `That said` (in fixed use) · `Ultimately` · `Subsequently` · `Thereby` · `Notably` · `Conversely` · `In today's fast-paced world` · `It is crucial to` · `When it comes to` · `At the end of the day`

### A.3 Tier 3 — constructions (word bans won't catch these)

- The **rule of three**: three parallel adjectives/phrases/examples as a rhythm.
- **Negative parallelism:** "It's not just X, it's Y." / "Not only … but also."
- **Empty analogy:** "It's like …" adding no information.
- **Forced closure:** a final sentence summarizing the paragraph.
- **Symmetric balance:** every claim paired with an equal counter-claim.
- **Em-dash punching** at sales-copy density (a genuine tell per Weisberg; note some humans overuse em dashes too — check *variation*, not presence).
- **Rhetorical-question openers** used repeatedly.
- **Uniform bullet triads** with identical grammatical shape.
- **Nominalization chains:** "facilitate the implementation of" → "do".

### A.4 Tier 4 — register and rhythm signatures

- Latinate wrappers: utilize, facilitate, leverage, implement, commence, endeavor, prior to, in order to, a majority of, a plethora of.
- Uniformly mid-length sentences (15–25 words).
- Uniformly formal register with zero contractions.
- Positive/motivational closure ("…and that's a good thing", "the future is bright").
- Hedging density that doesn't track actual uncertainty.
- "As many experts have noted" — fake authority without names.

### A.5 Counter-signals to *add* (the inverse list)

Concrete numbers · names · dates · firsthand observations · contractions · fragments · questions asked and answered · asides · positions taken · hedges placed only where real · short paragraphs · sentence openers that repeat like a human's · one genuine oddity per piece.

---

# Appendix B. The Technique Checklist (Ranked by Measured Leverage)

**Tier 1 — do these first (highest impact, honest gains)**
1. Structural rewrite: reorder, merge, split paragraphs (15–25%).
2. Sentence-rhythm enforcement: range floor + mid-band cap + fragments (10–20%).
3. Specificity injection: names/numbers/dates; delete generic claims (10–15%).
4. Human-written bookends (intro + conclusion) (15–25%).
5. Kill stock transitions and throat-clearing sentences.
6. Fact-diff pass (numbers/quotes/names both directions) — mandatory, not optional.

**Tier 2 — strong secondary moves**
7. Stance and opinion sentences; selective de-hedging.
8. Paragraph-length variance (one-liners between long ones).
9. Register shifts (colloquial aside in formal prose; first person where earned).
10. Contractions where register allows (3–5/paragraph).
11. Asides, parentheses, controlled digressions.
12. Break the topic-sentence template (open with detail/question/fragment).
13. Prompt-level: persona + named audience + countable constraints (generation-time).
14. Few-shot style transfer with 300–500 words of real samples.
15. Decoding: sampling + repetition penalty over greedy (−24 to −38 points for detectors).

**Tier 3 — useful polish**
16. Latinate→plain verb swaps (utilize→use).
17. Tell-word density reduction (cluster-aware, era-aware).
18. Punctuation profile variation (em-dash/semicolon/colon rates).
19. Ban-list constructions ("not just X but Y", forced triads).
20. Delete summarizing sentences at paragraph ends.
21. Section-level processing for consistency (avoid tonal seams).
22. Cross-model paraphrase chain (≤2 passes, fact-check each).
23. Best-of-N generation with quality/score selection.

**Tier 4 — automation-specific**
24. Adaptive anti-copy resampling with digit-exempt n-gram penalty.
25. Language-drift gate + resample.
26. Structure-preserving segmentation (headings/fences/lists verbatim).
27. Audit-revise loop for residual patterns.
28. Stochastic variation per pass (avoid deterministic fingerprints).
29. Telemetry on retries/penalties fired.

**Do not do**
30. Deliberate typos or fabricated errors (segmented detectors ignore them; you look careless).
31. Sprinkling a few "human" sentences into unchanged AI text (per-sentence classifiers see the rest).
32. Inventing specifics to raise perplexity (integrity failure).
33. Aggressive third-party rewriters without fact-checking (documented claim corruption).
34. Chasing a single detector score to zero (meaningless, unstable, and the wrong objective).

---

# Appendix C. Prompt Library

**C.1 — Humanization instruction (canonical, as used by this repo)**
```
Rewrite the text below so it reads like a person wrote it, not a language model.

Reorganize it as you see fit. Vary sentence length on purpose. Cut hedging,
throat-clearing, and any sentence that only announces what comes next.
Prefer the concrete word over the abstract one. It is fine to sound uneven.

Every fact, number, unit, date, name and quotation must survive unchanged.
```

**C.2 — Style extraction (run once on 3–5 of your best pieces)**
```
Analyze the attached samples of my writing. Produce a style guide as
instructions (not descriptions) covering: (1) three to five core voice traits,
each with one on-brand and one off-brand example sentence; (2) sentence length
range and how often I use fragments; (3) how I open and close a piece;
(4) words/phrases I use often and words I never use; (5) punctuation habits;
(6) how I use evidence: numbers, names, examples; (7) paragraph length and
structure. Write every item as an instruction, e.g. "Open with the claim."
```

**C.3 — Few-shot voice transfer**
```
Below are three samples of my writing: a blog intro, a customer email, and a
LinkedIn post.
Copy: sentence length mix, how I open, word choice, how direct I am, how I
use evidence.
Ignore: the topics, product names, and any facts in the samples.
Then rewrite the draft below in that voice.
```

**C.4 — Hard-constraint generation**
```
Write this in a conversational academic style. Constraints:
- Sentence lengths vary between 5 and 40 words; never two consecutive
  sentences within 5 words of each other length; at least one fragment of
  ≤5 words per paragraph.
- Never use: furthermore, moreover, additionally, in conclusion, it is
  important to note, delve, crucial, leverage, robust, seamless.
- No "not just X but Y"; no lists of exactly three parallel adjectives;
  no paragraph-ending summary sentence.
- Every claim names something concrete: a person, an organization, a number,
  a date. If a fact is missing, write [NEED: what fact] — do not invent it.
- State a position in the first sentence of the discussion section.
```

**C.5 — Fact-safe section rewrite (pipeline use)**
```
Rewrite only the prose below. Keep ALL numbers, dates, units, URLs, names,
and quoted strings byte-for-byte identical. Keep markdown headings and code
fences unchanged. Vary sentence length and structure; delete throat-clearing;
prefer concrete words. Return only the rewritten text.
```

**C.6 — Audit prompt (post-pass)**
```
Review this rewritten text for: (1) facts that changed from the source
(numbers, names, dates, quotes); (2) remaining formulaic transitions;
(3) uniform sentence rhythm (list any run of 3+ sentences within 5 words of
each other in length); (4) generic claims without specifics. Output a
punch list only, not a rewrite.
```

---

# Appendix D. Metric Reference

## D.1 Formulas

| Metric | Formula | Notes |
|---|---|---|
| Perplexity | `PPL = exp(−(1/N) Σ log p(x_i \| x_<i))` | Probe-relative; declare the model |
| Burstiness index | `B = (σ_L − μ_L)/(σ_L + μ_L)` ∈ [−1,1] | Sentence lengths `L` |
| Coefficient of variation | `CV = σ_L / μ_L` | Common alternative |
| Range floor | `max(L) − min(L)` | Target ≥ 20 words |
| Mid-band cap | `#{L ∈ [10,20]} / #sentences` | Target < 0.5 |
| Type-token ratio | `TTR = types / tokens` | Length-sensitive; use MATTR for comparison |
| N-gram copy rate | `max(overlap_out→draft, overlap_draft→out, verbatim sentences)` | Both directions; CJK char-grams |
| Draft coverage | `#{draft grams present in output} / #{draft grams}` | Defeats filler dilution |
| Fact recall | `#{facts in both} / #{facts in draft}` | Also track *added* facts (must be ~0) |
| Rank histogram | % tokens in top-10 / 11–100 / 101–1000 / >1000 | GLTR-style |
| Binoculars score | `PPL_observer(x) / cross-PPL(x)` | Normalized ratio; strong at low FPR |
| TV bound | `AUROC ≤ ½ + TV − TV²/2` | Impossibility ceiling (Sadasivan et al.) |

## D.2 Reporting rules

1. Declare probe model(s), operating point (FPR), and tool version for every external score.
2. Report ranges across ≥3 runs for anything stochastic.
3. Always pair style metrics with fidelity metrics — a humanization claim without `fact_recall` is unverified.
4. Length-match any lexical-richness comparison; exclude markup, code, and format blocks from prose metrics (measure them separately as format recall).
5. Include an authentic-human control slice (two-sided evaluation).
6. Detector scores are diagnostics, never objectives and never evidence of authorship.

---

# References

**Detection benchmarks and theory**

1. Dugan, L., Hwang, A., Trhlik, F., Ludan, J. M., Zhu, A., Xu, H., Ippolito, D., & Callison-Burch, C. (2024). *RAID: A Shared Benchmark for Robust Evaluation of Machine-Generated Text Detectors*. ACL 2024. https://arxiv.org/abs/2405.07940 · https://raid-bench.xyz/
2. Dugan, L. et al. (2025). *GenAI Content Detection Task 3: Cross-Domain Machine-Generated Text Detection* (RAID shared task). https://www.cis.upenn.edu/~ccb/publications/raid-shared-task.pdf
3. Sadasivan, V. S., Kumar, A., Balasubramanian, S., Wang, W., & Feizi, S. (2023/2024). *Can AI-Generated Text be Reliably Detected?* arXiv:2303.11156. https://arxiv.org/pdf/2303.11156
4. Krishna, K., Song, Y., Karpovich, M., & Ribeiro, M. T. (2023). *Paraphrasing evades detectors of AI-generated text, but retrieval and evasion remain challenging* (DIPPER). arXiv:2303.13408.
5. Wu, J. et al. (2024). *DetectRL: Benchmarking LLM-Generated Text Detection in Realistic Scenarios*. EMNLP 2024.
6. *Attacking Only Half the Data: Two-Sided Evaluation of AI-Text Detector Robustness* (2026). arXiv:2610.18151. https://arxiv.org/html/2610.18151

**Detection methods**

7. Mitchell, E., Lee, K., Khazatsky, A., Manning, C. D., & Finn, C. (2023). *DetectGPT: Zero-Shot Machine-Generated Text Detection using Probability Curvature*. ICML 2023.
8. Hans, A., Schwarzschild, A., Chaturvedi, S., Newhouse, S., Suresh, A., & Hsu, M. (2024). *Binoculars: Detecting Machine-Generated Text with Zero-Shot Cross-Model Classification*. ICML 2024.
9. Wang, Y. et al. (2023). *Fast-DetectGPT: Efficient Zero-Shot Detection of Machine-Generated Text via Conditional Probability Curvature*. ICLR 2024.
10. Gehrmann, S., Strobelt, H., & Rush, A. M. (2019). *GLTR: Statistical Detection and Visualization of Generated Text*. ACL 2019.
11. Krishna, K. et al. (2023). *Retrieval-based detection of machine-generated text* (anti-paraphrase retrieval detector).
12. Sadasivan, V. S. et al. — see #3; related: *Recursive paraphrasing attacks* summarized in alphaXiv overview, 2025. https://www.alphaxiv.org/abs/2303.11156

**Bias, accuracy, and human evaluation**

13. Liang, W., Yuksekgonul, M., Mao, Y., Wu, E., & Zou, J. (2023). *GPT detectors are biased against non-native English writers*. Patterns (Cell Press), 4(7). https://www.sciencedirect.com/science/article/pii/S2589004223001302
14. Weber-Wulff, D. et al. (2023). *Testing of detection tools for AI-generated text*. International Journal for Educational Integrity, 19(26).
15. Perkins, M. et al. (2024). Academic integrity evaluation of AI detectors (805 tests; 39.5% → 17.4% under adversarial edits).
16. Pratama, A. (2025). Accuracy–bias trade-off in AI detectors. *PeerJ Computer Science*.
17. OpenAI (2023). *New AI classifier for indicating AI-written text* (26% TPR / 9% FPR; retired 20 July 2023). https://openai.com/index/new-ai-classifier-for-indicating-ai-written-text/
18. Fleckenstein, L. et al. (2024). Educator accuracy identifying AI essays (~38%).
19. Scarfe, P. et al. (2024). Blind study: 94% of 100%-AI exam submissions undetected by human markers.
20. Kofinas, M. et al. (2025). Markers cannot reliably distinguish human/AI/modified assessments; suspicion biased marking.
21. Sears, S., & Weisberg, D. S. (2026). *Bot or not: Can people tell the difference between stories written by a human or by an AI system?* Judgment and Decision Making, 21:e21. doi:10.1017/jdm.2026.10042

**Linguistic and stylometric analysis of AI vs. human text**

22. *Differentiating Between Human-Written and AI-Generated Texts Using Automatically Extracted Linguistic Features* (2024). arXiv:2407.03646. https://arxiv.org/abs/2407.03646
23. El Attar, Y., Dönmez, E., Maurer, M., & Falenska, A. (2026). *A Systematic Analysis of Linguistic Features in AI-Generated English Text Detection Across Domains and Models*. arXiv:2606.04177. https://arxiv.org/abs/2606.04177
24. Kobak, D., González-Márquez, R., Horvát, E.-Á., & Lause, J. (2024/2025). *Delving into ChatGPT usage in academic writing through excess vocabulary* (15.1M PubMed abstracts). Science Advances / arXiv:2406.07016.
25. Forgas, A. et al. (2026). *Lexical Traces of AI: Linguistic Impact of Generative Tools in Academic Abstracts*. Learned Publishing. doi:10.1002/leap.2067
26. Juzek, T., & Ward, A. (COLING 2025). Reader reactions to AI marker words; RLHF preference for formal register (Florida State University).
27. Geng, M., & Trotman, A. (ACL Findings 2025). Post-2024 decline of "delve" usage.
28. *A linguistic comparison between human- and AI-generated content* (2026). PMC12969083 / ScienceDirect S2589004226003512 (LIWC + SAGE, GPT-4o/Mistral/Llama 3.3).
29. *Hybrid deep learning for three-way classification of human-written, AI-generated, and AI-rephrased text* (2026). Nature Scientific Reports, s41598-026-73841-9. https://www.nature.com/articles/s41598-026-73841-9
30. *Scientific Writing in the Era of Large Language Models* (2025). Stroke (AHA), doi:10.1161/STROKEAHA.125.051913 (GPTZero + perplexity/readability analysis of cerebrovascular essays).
31. TextPulse.ai Research (2026). *Human versus AI Text Classification* (121,092 matched academic texts, 47 stylometric features, AUC 0.936/0.961). https://textpulse.ai/research/human-vs-ai-text-classification

**Stylometry and authorship attribution**

32. Burrows, J. (2002). *Delta: a measure of stylistic difference and a guide to likely authorship*. Literary and Linguistic Computing, 17(3).
33. Arjun, R., & Levitan, S. (2005). Frequent words/collocations for authorship attribution.
34. Evert, S., Proisl, T., Jannidis, F. et al. (2017). *Understanding and explaining Delta measures for authorship attribution*. Digital Scholarship in the Humanities.
35. Hoover, D. L. (2009). *Statistical Stylistics and Authorship Attribution*. (Function-word resistance to manipulation.)
36. *Idiolect-based textual features as evidence for authorship attribution* (2026). Humanities and Social Sciences Communications, s41599-026-08316-3 (>98% accuracy; top-120 frequent words; SHAP → function words/pronouns/punctuation).
37. *Stylometric comparisons of human versus AI-generated creative writing* (2025). Humanities and Social Sciences Communications, s41599-025-05986-3.
38. *A Machine Learning Framework for Authorship Identification From Texts* (Reuters-50-50; SVM + POS bigrams/punctuation, 88.8% → 91.3% CV).

**Watermarking**

39. Kirchenbauer, J. et al. (2023). *On the Reliability of Watermarks for Large Language Models*. ICLR 2024. arXiv:2306.04634.
40. Dathathri, S. et al. (2024). *Scalable watermarking for identifying large language model outputs*. Nature, 634. (SynthID-Text.)
41. Jovanović, M., Gloaguen, T., & Vechev, M. (2024). *Probing Google DeepMind's SynthID-Text Watermark* (watermark stealing; >90% scrubbing). ETH Zurich SRI Lab. https://www.sri.inf.ethz.ch/blog/probingsynthid
42. Liang, W. et al. (2025). *WaterPark: Robust and Transferable Watermarking* (EMNLP 2025 Findings) — SynthID TPR 0.998 → 0.498 (paraphrase) → 0.232 (translation).
43. *AI Watermark Evidence Fails Forensic Readiness* (2026). arXiv:2607.16010. https://arxiv.org/abs/2607.16010
44. *Robustness Assessment and Enhancement of Text Watermarking for Google's SynthID* (2025). arXiv:2508.20228.
45. *Vaporizer: Breaking Watermarking Schemes for Large Language Model Outputs* (2026). arXiv:2605.07481.
46. Opace Research (2026). *The SynthID-Text watermark, measured: wrong-key collapse and paraphrase*. https://opace.agency/tools/ai/content-verification-integrity/research/claude-synthid-text-watermark/
47. *Watermark Stealing in Large Language Models* (2025). ETH SRI Lab / ICLR.
48. OpenAI (2026). *textGrain* text watermark (announced 5 Oct 2026; EU rollout; API opt-in).

**Humanization methods and practice**

49. harshaneel/humanize (2026). *Nine levers from the detection literature* (perplexity injection, burstiness enforcement, hedge surgery, structural flattening, specificity insertion, voice/register, AI-transition removal, punctuation normalization, RLHF voice strip + audit-revise loop). https://github.com/harshaneel/humanize
50. MultipleChat Research (2026). *LLM Output Detection and Humanization: Technical Analysis* (prior-preservation and cross-model rewriting theorems; temperature/PPL/B effects). https://multiple.chat/ai-detector-working-principles
51. *How Does an AI Humanizer Actually Change the Text?* (2026). StealthGPT technical breakdown (three layers: perplexity, cadence, joints).
52. HumanizeDraft / UndetectedGPT / WriteMask / Phrasly practitioner guides (2026) — technique leverage estimates and workflow passes (cited inline).
53. Panickssery, N. (2025). *How to make an LLM write like someone else* (style-description + prompt-history few-shot pipeline). https://blog.ninapanickssery.com/p/how-to-make-an-llm-write-like-someone
54. GrowthX (2026). *ChatGPT prompts to sound more human* (persona/audience/banned-list/constraint patterns). https://growthx.ai/learn/chatgpt-prompts-sound-more-human
55. Baidu Cloud International (2026). *LLM Output Style Control: Engineering Practices to Make AI Write Like a Human* (system-prompt placement, few-shot pairs, spot-check regexes).

**Ethics, policy, and institutional response**

56. Cornell Center for Teaching Innovation (2025). *AI & Academic Integrity* (clear-and-convincing standard; detectors not sole evidence). https://teaching.cornell.edu/generative-artificial-intelligence/ai-academic-integrity
57. USA Today (2025). *Students are being falsely accused of using AI. It's harming them.*
58. NBC News (2026). *To avoid accusations of AI cheating, college students are turning to AI*. https://www.nbcnews.com/tech/internet/college-students-ai-cheating-detectors-humanizers-rcna253878
59. HEPI (2026). *Catching the wrong students: AI detection, international students and the fairness crisis in UK universities*. https://www.hepi.ac.uk/2026/07/20/catching-the-wrong-students-ai-detection-international-students-and-the-fairness-crisis-in-uk-universities/
60. University of Sydney Teaching@Sydney (2026). *False flags and broken trust — Can we tell if AI has been used?*
61. MIT Sloan (2024). Conclusion: AI detectors do not work; respond with assessment redesign.
62. Gallant, T. B., & UC San Diego Academic Integrity Office — guidance on unsupervised assessment and detection-free integrity practice.

**Repository sources (this codebase)**

63. `humanizer/hz.py` — canonical rewrite prompt (`INSTR`/`SEP`), fixed sampling parameters, usage and backend discovery.
64. `humanizer/promptfmt.py` — single source of truth for train/inference prompt format; empirical redundancy finding for the 70-token instruction; separator safety analysis over 13,427 samples.
65. `humanizer/textmetrics.py` — audit-hardened metric suite (copy/coverage/verbatim/fact_recall/order_agree/format_recall/degenerate/CJK-parallel grams); "no detector score participates."
66. `humanizer/copy_rate.py` — thin wrapper over `textmetrics.all_metrics`.
67. `humanizer/humanize.py` — adaptive anti-copy pipeline (threshold 0.35 → NoCopy-penalized resample, digits exempt), language-drift retries, `--keep-markdown`.
68. `humanizer/markdown_guard.py` — structure-preserving block rewrite and its documented pass-rate trade-off.
69. `humanizer/hz_text.py` — `missing_numbers`/`added_numbers`/`missing_urls`, `language_drift`, repetition and markup gates.
70. `README.md` / `AGENTS.md` — Ollama presets (Open Humanizer 4B, GoHumanizer 4B, Original Humanizer 12B), context budgeting, retry semantics, attribution to Stephen Yu's Humanizer Local Model.

**Corpus and reference tools**

71. RAID dataset and leaderboard: https://github.com/liamdugan/raid · https://raid-bench.xyz/leaderboard
72. MAGE benchmark (Li et al., 2024) — 27+ model families, cross-domain detection evaluation.
73. Wikipedia: *Signs of AI writing* (editor field guide; tell-word eras). https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing
74. isitslop.io — *AI words list: the phrases ChatGPT overuses* (aggregated measurements; used for cross-checking, not as primary source).
75. DeepSmith / TextSight / Leap / petitbacaye technical walkthroughs of detector pipelines (2026) — pipeline anatomy cross-checks cited inline.

---

*End of report. This document is a research synthesis compiled from the sources above; measured figures are attributed to their studies and should be re-verified before being quoted as current, since detector products, tell-word frequencies, and model outputs change continuously. Where practitioner blogs and vendor marketing conflict with peer-reviewed findings, the peer-reviewed findings are followed — and where those conflict with each other, the disagreement is stated rather than resolved.*

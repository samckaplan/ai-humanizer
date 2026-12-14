# Humanizing Text: A Research Report on Authentic, Faithful, and Effective Revision

**Prepared:** 14 December 2026  
**Repository:** `samckaplan/ai-humanizer`  
**Scope:** Human-centered revision of AI-assisted and other prose; writing quality, preservation of meaning, voice, evaluation, disclosure, and the limits of authorship detection.

> **Executive finding.** “Humanizing” text is best understood as helping a person communicate with more clarity, specificity, purpose, and recognizable voice—not as disguising a text’s origin or optimizing it against an AI detector. Strong revision begins with the writer’s intent and evidence, preserves claims and constraints, then changes only what improves the draft for its actual audience. No set of quirks, typos, slang, sentence-length variation, or detector scores can guarantee authenticity or prove who wrote a passage. A capable humanizer should be an editor under the writer’s direction, not a machine that silently substitutes its own ideas or promises undetectability.

---

## Abstract

The term *humanize text* is used to describe several different activities: making stiff prose easier to read; adapting a draft to a specific audience; recovering an author’s own voice; editing machine-generated language; and attempting to make AI-generated writing appear human-authored. Those goals are not equivalent. This report separates the legitimate craft of revision from authorship concealment and reviews evidence from research on paraphrase quality, automated text detection, detector robustness, multilingual fairness, authorship and provenance, and human–AI co-writing.

Across the literature, an important distinction recurs: surface fluency is not the same as communicative quality, and similarity of wording is not proof of fidelity. A rewrite may read smoothly while introducing a false fact, weakening a caveat, changing the author’s stance, or erasing a distinctive voice. Conversely, a plain, repetitive, translated, highly structured, or non-native-English passage is not therefore machine-authored. Research on AI detectors shows that results vary with text length, genre, generator, editing, and evaluation conditions. Some detector studies find large performance changes after paraphrase; others show that robustness can improve in specific settings. This is not evidence that any one detector result proves authorship. It is evidence that detection is a different task from editing and that “human-sounding” is not a reliable measurable target.

The report proposes a practical framework—**Intent, Invariants, Voice, Structure, Language, Verification, Ownership**—and a quality model covering factual fidelity, semantic fidelity, usefulness, voice, readability, and transparency. It includes an editorial workflow, prompts, a worked example, evaluation guidance, safeguards, and recommendations tailored to this repository’s local-first editor. The central recommendation is to optimize revisions for the writer’s real communication goals and to let the human accept, reject, or repair every substantive change.

**Keywords:** AI-assisted writing; humanization; revision; authorial voice; paraphrasing; factuality; text detection; provenance; disclosure; human–AI interaction.

---

## 1. Why “humanize” needs a more precise definition

“Humanize this” can mean “make it warmer,” “make it less formal,” “make it easier to follow,” “make it sound like me,” “make it less generic,” or “make a detector call it human.” A tool that treats those as one objective is likely to over-edit. A rewrite can become more casual but less appropriate, more varied but less coherent, or more persuasive but less accurate. “Human-like” is not a quality rubric.

A useful distinction is between **reader-facing editorial objectives** and **provenance-concealment objectives**:

| Reader-facing editorial objective | What success looks like |
|---|---|
| Clarity | A reader can understand the point and the relationships between ideas. |
| Audience fit | The level of detail, terminology, tone, and context fit the intended reader and situation. |
| Voice | The draft reflects the writer’s chosen stance, vocabulary, rhythm, and degree of formality. |
| Specificity | General statements are replaced with useful, supported details where available. |
| Naturalness | The language feels appropriate to the context, not artificially stiff or overproduced. |
| Accessibility | The prose is understandable without removing necessary nuance or technical accuracy. |
| Fidelity | The revision preserves the source’s intended claims, qualifiers, names, dates, numbers, and uncertainty. |

By contrast, “make this pass as human,” “beat an AI detector,” or “remove evidence that AI was involved” makes appearance of origin the goal. That framing encourages needless distortions and makes false promises. The studies reviewed here do not establish any dependable transformation that proves human authorship or reliably defeats all current and future detectors. They instead show that performance is conditional and changes with samples, models, domain, length, and method.

### 1.1 Humanization is not a bag of verbal tics

A human voice is not equivalent to contractions, slang, first-person pronouns, anecdotes, sentence fragments, typos, or an irregular mix of long and short sentences. Those are stylistic choices, not authenticity tests. Adding them indiscriminately can make professional prose less clear and can misrepresent a writer. The relevant question is not “Does this contain enough quirks?” but “Does this say what this writer intends, in a way that suits this audience and occasion?”

### 1.2 Humanization is not simply paraphrasing

Paraphrase is a relationship between a source and a restatement. It can preserve an idea while changing its wording, but it can also shift emphasis, scope, certainty, or attribution. A paraphrase is not automatically accurate, original, ethical, or appropriate. When a task requires citation, paraphrasing does not remove the duty to cite the source. When facts are protected, wording changes must not change the facts.

### 1.3 Humanization is not authorship verification

A passage can be edited by a human, generated by a model, translated, co-written, or assembled from several processes. Its current style alone may not reliably reveal that history. Authorship is a claim about the process and contribution, not just a surface impression. Provenance records, draft history, disclosure, and context are conceptually different from a language classifier’s estimate.

---

## 2. What the research can—and cannot—tell us

This report is a **focused research synthesis**, not a registered systematic review or meta-analysis. It draws principally on peer-reviewed research and government technical material available by 14 December 2026, with emphasis on primary papers and explicit limitations. It does not independently reproduce detector experiments, and the underlying studies differ in corpora, models, prompt construction, length, language, thresholds, and publication date. Therefore, numerical findings are reported as results from particular study conditions, not universal rates.

Research on “humanization” itself is comparatively young and often operationalizes the goal as detector evasion, paraphrase fluency, semantic similarity, or preference ratings. That is a narrow lens. Detector-evasion experiments are useful for studying robustness, but they do not define good writing, authentic authorship, or ethical assistance. A detector that can be fooled is not proof that the result is genuinely human-authored; a detector that flags text is not proof that a person used AI.

The literature also moves quickly. Some detector studies test versions and generation models that have since changed. Results from a benchmark of one generation family should not be generalized to every modern service. Vendor reports can offer useful data but should be distinguished from independent replications, especially where the vendor evaluates its own tool. The safest reading is comparative and conditional: identify the evaluated population, text length, domain, model, threshold, and error metric before interpreting any claimed accuracy.

---

## 3. A model of high-quality human-centered revision

The following seven-part model treats a rewrite as a constrained editorial decision. The order matters: a tool should establish what the writer means before changing how it is said.

### 3.1 Intent: establish the communicative job

Before editing, identify:

- **Purpose:** explain, request, persuade, report, apologize, teach, entertain, or document?
- **Audience:** who is reading, what do they already know, and what do they need next?
- **Context:** email, essay, product copy, policy, personal note, documentation, or another genre?
- **Desired effect:** what should the reader understand, feel, decide, or do?
- **Constraints:** length, reading level, terminology, required structure, style guide, and policy.

A rewrite cannot be well judged without these. “More natural” for a note to a close colleague differs from “more natural” for a safety notice or a scientific abstract. When context is missing, a system should either ask a short clarifying question or preserve the apparent register and make conservative edits.

### 3.2 Invariants: mark what must not change

Before generating alternatives, identify the text’s **semantic invariants**:

1. Main claims and conclusions.
2. Evidence, sources, and attribution.
3. Names, dates, quantities, units, URLs, identifiers, and quoted language.
4. Negation, conditions, exceptions, and causal relationships.
5. Degree of certainty: “may,” “suggests,” “is associated with,” and “proves” are not interchangeable.
6. Scope: “some,” “most,” “all,” and “only” are not stylistic variants.
7. Speaker, point of view, commitments, and responsibility.
8. Any explicit protected phrases or technical terminology.

This is the most important safeguard against a common failure: a polished sentence can silently become a different sentence. The writer should see a diff, and high-risk tokens should be checked automatically where possible and visually before acceptance.

### 3.3 Voice: preserve intentional identity, not a stereotype

Voice is a pattern of choices shaped by the writer, genre, audience, language, discipline, and moment. It includes stance, register, directness, vocabulary, rhythm, and rhetorical habits. A short sample cannot fully represent a person’s style; a single “voice profile” can also freeze a writer into a caricature. Style adaptation should therefore be based on explicit, adjustable preferences such as:

- “warm and concise, but not chatty”
- “plain language; retain technical terms that matter”
- “confident without overstating evidence”
- “use first person only where the writer has made a personal observation”
- “keep the paragraph structure and preserve my understated tone”

A good system asks what to retain and gives the writer control. It should not infer personal identity from a few sentences or invent personal details to simulate a life experience.

### 3.4 Structure: make the reasoning visible

Readers often experience a draft as “robotic” when its reasoning is generic or its paragraph structure is repetitive—not merely because individual words are formal. Useful structural revisions include:

- Lead with the point the reader needs, rather than a broad throat-clearing sentence.
- Give each paragraph one main job and a clear link to the next.
- Replace formulaic transitions with an explicit logical relationship (contrast, cause, example, qualification, consequence).
- Put evidence near the claim it supports.
- Remove repeated conclusions and redundant signposting.
- Keep lists when they improve scanning; do not turn every idea into a list for visual variety.
- Preserve uncertainty and counterarguments when they are part of the writer’s reasoning.

A rewrite should improve the argument’s path, not simply rearrange sentences at random.

### 3.5 Language: prefer precise, economical choices

At the sentence level, useful revision can include:

- Replace vague abstractions with concrete nouns and verbs, when the source supports the detail.
- Prefer direct syntax when it makes agency and causality clearer.
- Remove filler phrases, stock openings, and repeated summaries.
- Vary sentence structure when it improves emphasis or readability, not to meet a quota.
- Use contractions or conversational wording only when appropriate to the context.
- Retain specialized terms when they are more precise than an everyday substitute.
- Avoid forced synonym swaps: a near-synonym can change technical meaning, connotation, or register.
- Do not introduce deliberate errors, awkwardness, or false personal anecdotes as a signal of humanness.

Natural prose is context-sensitive. Replacing every passive construction, every long sentence, or every formal word is not a universal improvement. The test is whether the revision is more useful to the intended reader while remaining faithful.

### 3.6 Verification: check the result, not just the fluency

After rewriting, compare the output to the source. Ask:

- Are all original claims still present, or has the rewrite omitted a key limitation?
- Does any new fact, explanation, example, citation, or personal experience appear?
- Did a possibility become a certainty, or a correlation become a cause?
- Do numbers, dates, names, units, citations, and quotations match exactly?
- Does the new paragraph still answer the original question?
- Is the tone appropriate, or has it become too casual, emphatic, or persuasive?
- Is the text still the writer’s intended position?

No automated similarity score can replace this review. Semantic similarity can overlook changed negation, a dropped exception, or an invented detail; lexical similarity can penalize a faithful reorganization. High-stakes factual content warrants source checking, not just a second model pass.

### 3.7 Ownership: the writer makes the final choices

The writer should remain able to inspect, accept, reject, and modify the result. “Human in the loop” should mean more than a human clicking an accept button. Research on AI-assisted writing has begun to examine degrees of active engagement and revision; for example, [a 2024 analysis using the CoAuthor dataset](https://arxiv.org/abs/2412.07200) analyzes how writers’ interactions with suggestions relate to essay features. Such observational or dataset-based findings are not a universal causal guarantee, but they support a design principle: preserve opportunities for judgment and editing rather than hiding the model’s contribution behind a one-click replacement.

The best editing system reduces labor without taking away agency. It explains what changed, protects the source, lets the user recover prior drafts, and makes factual or stylistic changes reviewable.

---

## 4. Evidence from paraphrasing and humanizer studies

### 4.1 Paraphrases can preserve meaning imperfectly

Krishna et al.’s DIPPER study (NeurIPS 2023) built a context-aware paragraph paraphraser and tested it against several detectors. The paper demonstrates that substantial stylistic transformation can coexist with high measured semantic similarity in selected settings, while also noting failure modes such as changes to proper names or omission of content. This is useful evidence that “different wording” and “different meaning” are not the same variable. It is not evidence that paraphrases are always faithful, that detector evasion equals human authorship, or that the findings generalize to all models and genres.

The key lesson for an editor is operational: evaluate **fidelity directly**. A fluent rewrite can still alter named entities, certainty, or the logic between sentences. For a humanizer, semantic preservation should be a constraint with explicit review, not a vague promise attached to a rewrite button.

### 4.2 Quality varies among tools and rewrite strategies

A 2025 study by Masrour, Emi, and Spero audits 19 humanizer/paraphrasing tools and describes a wide range of faithfulness and fluency. The authors distinguish outputs that retain the source’s tone and complexity from outputs that degrade quality or distort meaning. The study is relevant because it examines the tool category directly, but its detector-oriented framing, sample selection, and authors’ organizational context should be considered when interpreting its conclusions. Its qualitative insight is practical: some systems replace words mechanically; some rewrite at paragraph scale; both approaches can fail, in different ways.

A controlled synonym pass tends to preserve nearby sentence structure but may leave the text awkward or semantically imprecise. A broad generative rewrite can improve coherence, but it gives the model more room to omit, infer, or invent. Neither is inherently safer. The right degree of freedom depends on the task, the protected content, and how carefully the writer will review the output.

### 4.3 Detector evasion findings are not a writing recipe

DIPPER and subsequent studies demonstrate that detector behavior can change after paraphrase. [RAID, a large benchmark introduced at ACL 2024](https://aclanthology.org/2024.acl-long.674/), evaluates detectors across multiple models, domains, decoding strategies, and transformations; its authors report vulnerabilities to shifts in generation conditions and adversarial modifications. Separate studies have also proposed detector defenses or tested detector-guided transformations. Together, these papers reveal a changing, model-specific measurement landscape—not a stable formula for “human text.”

This report deliberately does not turn those experiments into a step-by-step detector-evasion guide. In editorial practice, optimizing a draft to a detector’s score risks degrading it, encourages concealment, and produces no reliable authorship evidence. Use detector studies to understand measurement limitations and the need for fair evaluation, not to define the goal of revision.

---

## 5. What automated AI-writing detectors can and cannot establish

### 5.1 Accuracy depends on the evaluation question

A classifier does not observe a writer’s process. It estimates whether a sample resembles patterns in the data and conditions it was designed to classify. A headline accuracy number can obscure:

- the base rate of AI-assisted writing in the evaluated population;
- the false-positive and false-negative rates at the chosen threshold;
- whether human and generated texts were matched by topic, length, genre, and editing;
- whether the evaluated model and writing style were represented in training;
- how the result changes after ordinary editing, translation, or a new model;
- whether the tool returns “uncertain” or only a binary label.

Where a false accusation could have serious consequences, a detector score should not be treated as a verdict. A high score can coexist with false positives; a low score does not establish a human process. A percentage shown by one vendor may not be comparable to another vendor’s “probability,” “confidence,” or percentage because the calibration and evaluation procedures can differ.

### 5.2 Robustness is a real scientific challenge

Weber-Wulff et al. (2023) tested 14 tools on a defined set of human, machine-translated, generated, manually edited, and paraphrased documents. Their reported results showed substantial variation and a decline in performance for modified text. RAID (Dugan et al., ACL 2024) expanded evaluation across a much broader set of generations and attacks and found that detectors could be affected by model, domain, decoding, and adversarial variation. These studies establish that benchmark setup matters. They do not imply that all tools always fail, nor that a score from any one experiment predicts a later detector version.

The useful principle is **distribution shift**: a detector evaluated on one cohort, genre, or generator may not transfer reliably to another. Robust claims require independent, representative test sets, disclosed thresholds, separate reporting of false positives and false negatives, and repeated evaluation as models change.

### 5.3 Fairness and language variation

Liang et al. (2023), in *Patterns*, reported that seven early detectors falsely labeled a substantial share of human-written TOEFL essays by non-native English writers in their evaluated setting. Their analysis associated the effect with the essays’ more predictable language patterns and showed that vocabulary changes affected detector outcomes. This work is important evidence of a risk, not proof that every modern detector has the same bias or the same error rate. Later work and vendor evaluations have reached different conclusions under other datasets, versions, populations, and methods. Those disagreements reinforce the need for independent, current, representative audits rather than universal claims.

The ethical consequence is clear even amid uncertainty: plain language, standard grammar, translation, disability-related writing patterns, limited English proficiency, formulaic academic genres, and strict templates must not be treated as evidence of AI use. A tool should not tell a writer to imitate a native speaker, add errors, or change a legitimate style to avoid a classifier. A fairness-aware editor improves access and clarity without treating linguistic difference as a defect.

### 5.4 Watermarks and provenance are different from style detection

NIST’s 2024 report, *Reducing Risks Posed by Synthetic Content*, surveys watermarking, metadata, provenance, and content detection. It notes that text is particularly challenging to watermark: text is easy to edit or paraphrase, short passages offer little signal, and some kinds of text provide few plausible word choices. A watermark may offer useful provenance evidence when available and validated, but absence of a watermark does not prove human origin. Provenance, authorship, factual truth, and quality are separate questions.

A sound policy therefore favors transparent process evidence where appropriate—drafts, revision history, citations, a disclosure statement, or a provider’s verifiable provenance record—over speculation from style alone. No provenance mechanism is universal; records can be absent, incomplete, or separated from copied text.

---

## 6. A practical editorial workflow

The following workflow is suitable for a human editor or an AI-assisted writing interface. It favors minimal, explainable changes and can be used for an email, article, report, essay, or product message.

### Step 1: Read before rewriting

Identify the central point, intended reader, desired action, and current tone. Do not start with synonym replacement. If the draft is ambiguous, preserve the author’s wording or ask a question rather than resolving ambiguity on their behalf.

### Step 2: Separate content from expression

Make a quick inventory of claims, supporting facts, caveats, quotations, references, numbers, names, and requirements. Mark anything the rewrite must retain verbatim or exactly in meaning. Identify any sentence that is unclear because the source itself is unclear; do not invent a resolution.

### Step 3: Diagnose the actual friction

Name a small number of problems, such as: “the ask appears too late,” “the same reason is repeated,” “this clause hides who is responsible,” or “the tone sounds more formal than the audience requires.” Avoid diagnosis by stereotype (“too polished,” “too AI-like”) because that does not tell the editor what reader problem to solve.

### Step 4: Make the smallest useful intervention

Prefer local edits when a sentence works. Restructure a paragraph only if its reasoning or order is confusing. Rewrite the whole document only when requested or when the overall organization truly prevents comprehension. Smaller changes are easier to review and less likely to disturb facts and voice.

### Step 5: Review two layers separately

**Editorial review:** Does the text read clearly, fit the audience, and express the intended stance?  
**Fidelity review:** Are claims, constraints, numbers, names, uncertainty, and citations preserved?  
Do not let high fluency substitute for the second review.

### Step 6: Make changes legible

Show the original and revised text, or a tracked diff. Where the system made a substantive edit, give a short explanation such as “Moved the request to the first sentence” or “Preserved the caveat while shortening the clause.” Do not claim a factual check unless a reliable source was actually consulted.

### Step 7: Let the writer decide

Offer accept/reject, undo, restore, and manual editing. Treat model output as a proposal. Do not automatically overwrite the only copy. Store private drafts and history according to the product’s privacy promises; do not send text to unrelated third parties without informed user choice.

### Step 8: Disclose when the context requires it

Follow the relevant institution, employer, publisher, client, or platform policy. If a policy requires disclosure, a rewrite should not be used to hide assistance. Disclosure language should accurately describe what the tool did—for example, language polishing versus generating analysis—rather than making a broader or narrower claim than the actual workflow supports.

---

## 7. Prompt patterns for useful, faithful revision

These prompt patterns are designed around reader-facing quality. They should be adapted to the writer’s context and do not guarantee factual correctness.

### 7.1 Conservative clarity edit

> Edit this text for clarity and natural flow for **[audience]**. Preserve the author’s meaning, claims, uncertainty, names, dates, numbers, quotations, citations, and technical terms. Do not add facts, examples, anecdotes, or personal experiences. Keep the existing tone unless a change is necessary for clarity. Make the smallest useful changes. Return the revised text, then list any wording that was ambiguous and left unresolved.

### 7.2 Voice-aware edit

> Revise for **[specific tone, e.g. warm and direct, but not casual]**. Retain the writer’s point of view, level of confidence, and degree of formality. Do not imitate a person from a short sample or invent biographical details. Keep these phrases/terms unchanged: **[protected text]**. After the revision, summarize the main changes so the writer can review them.

### 7.3 Structure-only edit

> Improve the order and transitions so the reasoning is easier to follow. Do not rewrite sentences unless needed to connect ideas. Preserve all evidence, qualifications, citations, and conclusions. Show the new paragraph order and explain why each move helps the reader.

### 7.4 Plain-language edit

> Make this easier for **[reader group]** to understand. Prefer shorter, direct phrasing where helpful, but retain necessary technical terms and explain them rather than replacing them inaccurately. Do not lower the precision of the claims or remove important caveats. Flag any sentence that cannot be simplified without changing its meaning.

### 7.5 Optional change ledger

For any mode, request a concise ledger with categories such as **clarity**, **structure**, **tone**, and **possible meaning change**. A model should be candid about uncertainty. It should never label a rewrite “verified” merely because a second generation agreed with the first.

---

## 8. Worked example: fix generic language without manufacturing a persona

**Draft:**  
“Your feedback is very important to us. We are currently working diligently to improve the experience and appreciate your patience while we continue to make enhancements.”

This wording is broad and repetitive. It does not tell the reader what is happening or what to expect. A useful revision depends on the facts the writer can actually confirm.

**Faithful version when the timing is unknown:**  
“Thanks for telling us about the problem. We’re looking into it, but I don’t have a fix date yet. I’ll share an update when I know more.”

This revision is more direct, but it is appropriate **only if** the sender is in fact looking into the issue and can share an update. It also introduces first person, which is a choice the sender should approve.

**Safer version when those facts are not confirmed:**  
“Thanks for the feedback. We’ve received it and will share an update when we have more information.”

The second version stays closer to the known facts. Neither version needs a deliberately quirky phrase, misspelling, slang, or added personal anecdote. The “human” improvement comes from specificity and honest expectations, not imitation.

---

## 9. How to evaluate a humanizer responsibly

A serious evaluation should assess the actual writing task, not just detector outputs. The following dimensions can be measured or reviewed by people.

### 9.1 Core quality dimensions

| Dimension | Example evaluation question | Possible method |
|---|---|---|
| Meaning fidelity | Does the revision preserve the source’s claims, qualifiers, and intent? | Human comparison against a claim checklist; targeted contradiction checks. |
| Factual fidelity | Did the revision alter or invent names, quantities, dates, sources, or causal statements? | Exact protected-span checks plus source-based review. |
| Fluency | Is the text grammatical and easy to read in the intended context? | Human ratings; task-specific error review. |
| Audience fit | Can the intended reader understand and use it? | Comprehension tasks with representative readers. |
| Voice fit | Does the writer consider it consistent with the requested tone and their intention? | Writer preference and accept/edit/reject feedback. |
| Usefulness | Does it solve the problem that motivated revision? | Task completion, clarity, or reader response. |
| Transparency | Can the writer see what changed and recover the original? | Diff visibility, undo, history, and user testing. |
| Equity | Does the tool help without penalizing dialect, language background, genre, or disability? | Disaggregated evaluation with consent and representative samples. |

### 9.2 Do not collapse quality to one score

A single “human score” or perplexity measure cannot represent voice, truth, audience fit, and ethical authorship. Perplexity describes model-relative predictability; it is not a universal quality score, and predictable writing can be appropriate or necessary. Likewise, lexical diversity can reward unnecessary word substitutions, and a generic preference vote can reward a fluent but inaccurate rewrite.

A multi-objective scorecard is more honest. For example, an edit might improve readability while slightly changing tone; the writer should see that trade-off instead of receiving an opaque combined number. In evaluation, report both average performance and severe failures (invented facts, dropped negations, altered numbers, or fabricated citations). Safety-critical errors should not disappear inside a good mean score.

### 9.3 Evaluate with real counterfactuals

Compare revisions of the **same source text** under different instructions; match length and context; include diverse genres, language backgrounds, and original human writing; and have writers review their own texts where feasible. Ask whether changes were useful and faithful, not simply whether raters guessed an origin. A detector benchmark can be a separate research artifact, but it should not serve as the product’s measure of writing quality.

### 9.4 Preserve privacy in research and product evaluation

Writing drafts may contain confidential, personal, legal, medical, employment, or unpublished material. Evaluation should use consented or synthetic examples where possible, minimize retention, restrict access, and avoid sending user text to a service that the user did not choose. Avoid collecting more personal style material than needed. Do not turn drafts into training data without transparent, meaningful authorization.

---

## 10. Common failure modes and their remedies

### 10.1 Meaning drift
**Failure:** A rewrite makes a cautious claim sound certain or changes a conditional claim into a general rule.  
**Remedy:** Protect modality and scope; compare a claim checklist; show substantive changes.

### 10.2 Hallucinated specificity
**Failure:** A generic passage becomes more vivid because the model adds a statistic, event, citation, or personal experience that was never supplied.  
**Remedy:** Prohibit unsupported additions; use placeholders or ask the writer for missing facts; verify external claims against sources.

### 10.3 Thesaurus churn
**Failure:** Synonyms are swapped for novelty even though they are less precise, less natural, or technically wrong.  
**Remedy:** Edit for a stated reader problem, not lexical difference. Preserve domain terms.

### 10.4 Voice flattening
**Failure:** Distinctive phrasing, humor, restraint, cultural register, or deliberate repetition is standardized into generic professional prose.  
**Remedy:** Let the writer specify what to retain; use a conservative-edit option; expose the diff.

### 10.5 Artificial “human” cues
**Failure:** The tool adds slang, contractions, errors, choppy sentences, or personal pronouns regardless of context.  
**Remedy:** Treat such features as optional stylistic choices, never as evidence of authorship or universal naturalness.

### 10.6 Context-free rewriting
**Failure:** A system changes a sentence without knowing the audience, genre, intended effect, or surrounding document.  
**Remedy:** Use document context when the user permits it; otherwise ask for purpose or make restrained local edits.

### 10.7 Detector chasing
**Failure:** The user repeatedly rewrites based on detector feedback, creating unstable prose and false confidence.  
**Remedy:** Refocus on clarity, fidelity, voice, and applicable disclosure rules. Do not claim that any detector outcome proves authorship.

### 10.8 Translation and language bias
**Failure:** A system treats multilingual or nonstandard English as defective, or changes the writer’s voice toward a single prestige variety.  
**Remedy:** Ask whether the aim is comprehension, a specific register, or language learning. Preserve dialect and identity unless the writer requests a different convention. Measure product errors across language communities.

---

## 11. Implications for this repository’s editor

This repository describes Feather as a **local writing editor** that streams rewrites through Ollama, keeps drafts, diffs, document import, protected facts, and history on-device, and has explicit safeguards around model handling. Those features align well with a human-centered definition of humanization. The research suggests several concrete product directions.

### 11.1 Product language

Describe the feature as revision for clarity, tone, voice, or audience. Avoid claims such as “undetectable,” “bypass any detector,” or “guaranteed human.” A detector result is not a trustworthy product promise, and the research does not support a universal guarantee.

### 11.2 Make intent explicit

Offer a small set of clear modes, such as:

- **Clearer:** reduce ambiguity and unnecessary wording.
- **More natural:** improve flow while retaining the current register.
- **Warmer / more direct / more formal:** named tone controls.
- **Plain language:** simplify without removing precision.
- **Keep my voice:** conservative edits, with user-defined preferences.

Modes should describe observable editorial behavior rather than vague claims about human likeness. A single free-text instruction should remain available for advanced users.

### 11.3 Maintain protected-fact integrity

The existing protected-facts concept is valuable. Extend or test it for names, dates, numbers, units, URLs, citations, quoted phrases, negation, and uncertainty. Report any mismatch rather than silently accepting a rewrite. In long-document workflows, verify invariants across chunks and across the assembled final document, since local edits may interact at boundaries.

### 11.4 Keep the diff central

The diff is more than a convenience: it supports user agency, enables error detection, and makes the model’s intervention inspectable. Preserve a clear path to the original draft and history. Consider change summaries that distinguish purely stylistic edits from edits likely to affect claims or structure.

### 11.5 Keep privacy claims aligned with behavior

The local-first design can be an important differentiator. Keep the user informed about where inference occurs, which model is active, and whether any cloud feature is enabled. Do not infer that a local model output is fact-checked or private in every possible operational sense; describe the actual data boundary accurately.

### 11.6 Do not make detection the quality gate

The app should not use detector scores as a success metric, offer a “detector pass” mode, or alter prose to target a specific classifier. If educational or workplace users ask for help with disclosure, point them to the applicable policy and support transparent descriptions of the tool’s role.

### 11.7 Testing plan

Use synthetic or permissioned drafts, consistent with `AGENTS.md`. A practical QA suite can include:

1. **Protected facts:** dates, phone numbers, measurements, URLs, names, quoted text, and identifiers survive exact checks.
2. **Semantic edge cases:** negation, hedging, exceptions, causal claims, and “at least / no more than” constraints remain intact.
3. **Voice control:** outputs respond to explicit tone instructions without inserting unsupported personal claims.
4. **Long-document consistency:** headings, terminology, names, tense, and cross-chunk references stay consistent.
5. **Accessibility and language:** test distinct English varieties, second-language writing, short text, technical prose, and plain-language tasks without treating one style as the default.
6. **User agency:** verify that streaming interruptions cannot be mistaken for a completed rewrite, and that original text and undo/history behave as promised.
7. **Quality review:** human reviewers score clarity, fidelity, and task fit separately; record severe failures, not just average preference.

This recommendation is consistent with the repository’s local-first approach and its current user guidance to review meaning, names, dates, and numbers. The report is research context, not a replacement for project-specific QA or legal review.

---

## 12. Ethical and institutional considerations

### 12.1 Disclosure is contextual

There is no single disclosure rule for every context. Academic institutions, journals, employers, clients, and competitions may impose different requirements. Writers should check the relevant policy. Tool designers should not use “humanization” to encourage users to misrepresent the degree or kind of assistance received.

### 12.2 Attribution and citation remain necessary

Changing wording does not remove attribution duties. If ideas, facts, quotations, or evidence come from a source, cite that source under the relevant standard. A rewriting model should not invent citations or imply that a rewritten claim is newly researched.

### 12.3 Authenticity belongs to process and responsibility

A writer can use assistance while still exercising meaningful control over purpose, evidence, selection, judgment, and final accountability. Conversely, a superficial final edit does not automatically make a model-generated argument the writer’s own intellectual work. Definitions of authorship differ by field and policy. The safest standard is accurate disclosure and a clear account of who or what contributed which kinds of work.

### 12.4 Do not penalize linguistic difference

A product marketed as helping people “sound human” can inadvertently imply that only a narrow register or native-speaker dialect counts as human. It should support user-chosen language and register rather than erase variation. “Plain,” “formal,” “warm,” and “native-like” are not synonyms, and a tool should not silently equate them.

### 12.5 Avoid deceptive impersonation

Adapting a user’s own writing preferences is different from imitating another person to mislead readers. A system should not invent personal history, experiences, credentials, or emotional states. If a user requests a particular person’s voice, the safer alternative is to ask for non-identifying traits such as “concise, dry humor, short paragraphs,” and to avoid implying endorsement or authorship by that person.

---

## 13. Conclusions

The most defensible meaning of “humanize text” is **make a draft more effective for real people while keeping the writer’s meaning, agency, and responsibility intact**. That is a substantive editorial goal. It differs from changing surface statistics or trying to manufacture the appearance of human authorship.

The research supports five practical conclusions:

1. **There is no universal human style.** Good prose depends on audience, genre, purpose, language, and author preference.
2. **Meaning preservation must be checked explicitly.** Fluent paraphrase can still omit, invent, or distort content.
3. **Detector results are not authorship proof.** Accuracy and fairness depend on the sample, threshold, population, model, and date; methods and evidence change over time.
4. **Human agency is a design requirement.** Writers need visible diffs, protected content, undo, and control over substantive changes.
5. **Transparency is better than concealment.** When disclosure is required, a style rewrite should not be presented as a way around it.

A trustworthy humanizer does not insert fake imperfections or promise that nobody will know. It helps the writer decide what they mean, says it more clearly in the requested voice, protects what must not change, and makes every consequential edit reviewable.

---

## References and further reading

Primary sources are linked directly. Publication status and scope are noted where relevant.

1. **Liang, W., Yuksekgonul, M., Mao, Y., Wu, E., & Zou, J. (2023).** “GPT detectors are biased against non-native English writers.” *Patterns*, 4(7), 100779. [https://doi.org/10.1016/j.patter.2023.100779](https://doi.org/10.1016/j.patter.2023.100779). See also [arXiv version](https://arxiv.org/abs/2304.02819). Early detector versions and a particular TOEFL essay set; important fairness evidence with limitations in sample size and generalizability.
2. **Weber-Wulff, D., et al. (2023).** “Testing of detection tools for AI-generated text.” *International Journal for Educational Integrity*, 19, 26. [https://doi.org/10.1007/s40979-023-00146-z](https://doi.org/10.1007/s40979-023-00146-z). Evaluates a defined set of 14 tools and 54 test cases; versions and test period are specific to 2023.
3. **Krishna, K., Song, Y., Karpinska, M., Wieting, J., & Iyyer, M. (2023).** “Paraphrasing evades detectors of AI-generated text, but retrieval is an effective defense.” *Advances in Neural Information Processing Systems 36*. [https://proceedings.neurips.cc/paper_files/paper/2023/hash/575c450013d0e99e4b0ecf82bd1afaa4-Abstract-Conference.html](https://proceedings.neurips.cc/paper_files/paper/2023/hash/575c450013d0e99e4b0ecf82bd1afaa4-Abstract-Conference.html). Research on DIPPER, paraphrase behavior, and a provider-side retrieval defense; not a general writing-quality standard.
4. **Dugan, L., et al. (2024).** “RAID: A Shared Benchmark for Robust Evaluation of Machine-Generated Text Detectors.” *Proceedings of ACL 2024*, 12463–12492. [https://aclanthology.org/2024.acl-long.674/](https://aclanthology.org/2024.acl-long.674/). A broad benchmark spanning generators, domains, decoding strategies, and attacks.
5. **NIST (2024).** *Reducing Risks Posed by Synthetic Content: An Overview of Technical Approaches to Digital Content Transparency*. NIST AI 100-4. [https://doi.org/10.6028/NIST.AI.100-4](https://doi.org/10.6028/NIST.AI.100-4). Government technical overview covering provenance, watermarking, detection, and their limitations across modalities, including text.
6. **Masrour, E., Emi, B., & Spero, M. (2025).** “DAMAGE: Detecting Adversarially Modified AI Generated Text.” [arXiv:2501.03437](https://arxiv.org/abs/2501.03437). A preprint/workshop-related research line that studies humanizers and robustness; interpret detector and vendor-related claims with attention to the study’s evaluation design and authors’ context.
7. **Yeadon, W., et al. (2024).** “Evaluating AI and human authorship quality in academic writing through physics essays.” *European Journal of Physics*, 45. [https://doi.org/10.1088/1361-6404/ad669d](https://doi.org/10.1088/1361-6404/ad669d). A genre- and sample-specific blinded evaluation of essay quality and perceived authorship; not a universal detector benchmark.
8. **Reza, M., et al. (2025).** “Co-Writing with AI, on Human Terms: Aligning Research with User Demands Across the Writing Process.” [arXiv:2504.12488](https://arxiv.org/abs/2504.12488). A systematic review and interview study on writing support, user agency, and intervention across the writing process; preprint status should be checked when citing formally.
9. **Hwang, A. H.-C., et al. (2024).** “It was 80% me, 20% AI: Seeking Authenticity in Co-Writing with Large Language Models.” [arXiv:2411.13032](https://arxiv.org/abs/2411.13032). HCI research on professional writers’ perceptions and practices in co-writing; sample and study design are specific, and the paper discusses authenticity as process rather than a surface style property.
10. **CoAuthor project / Lee et al. (2022).** Dataset and interaction traces for human–AI collaborative writing. [https://coauthor.stanford.edu/](https://coauthor.stanford.edu/). Useful for process research; dataset behavior should not be generalized to every writing population or tool.
11. **“Modifying AI, Enhancing Essays: How Active Engagement with Generative AI Boosts Writing Quality” (2024).** [arXiv:2412.07200](https://arxiv.org/abs/2412.07200). Analysis of CoAuthor sessions and writing-quality measures; observational analysis and dataset scope limit causal interpretations.

### Citation note

The detector and humanizer field changes rapidly. Before using a numerical finding in policy, publication, or a high-stakes decision, consult the primary paper, confirm the tested system version and population, and distinguish false-positive rate, true-positive rate, accuracy, and calibration. Do not transfer a result from an older detector version or a narrow benchmark to an individual writer without additional evidence.


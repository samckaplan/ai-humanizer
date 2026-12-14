# Humanizing Text: A Research Report on Authentic, Faithful, and Effective Revision

**Prepared:** 14 December 2026  
**Repository:** `samckaplan/ai-humanizer`  
**Scope:** Human-centered revision of AI-assisted and other prose; writing quality, preservation of meaning, voice, evaluation, disclosure, authorship detection, and the design of AI editors that learn user-approved preferences.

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

## 13. How text detectors work in practice—and what is publicly known about platforms

This section answers “how do platforms detect AI?” without implying that their internal systems are fully public. Commercial detectors are proprietary and change over time. Public help pages describe products from the vendor’s perspective; their performance claims are not independent validation. A vendor’s product description is useful for understanding the kind of signal it says it uses, but it cannot tell an outside reader all of the model’s training data, thresholds, errors, or current behavior.

### 13.1 The main technical families

Most text-detection approaches are classifiers: they compare a passage with patterns learned from examples labeled human-written, model-generated, or a mixture. Some older or research methods explicitly calculate statistical features; newer commercial systems often use neural models that learn complex combinations of lexical, grammatical, structural, and contextual patterns. Some systems provide sentence- or span-level scores as well as a document label.

| Approach | What it does in broad terms | Important limitation |
|---|---|---|
| Supervised classifier | Learns to distinguish examples of human and generated writing, then predicts a class or score for a new passage. | Learns the training set’s patterns and blind spots; model, genre, prompt, editing, and language shifts can change results. |
| Predictability / perturbation statistics | Measures how expected a sequence is under one or more language models, or how model likelihood changes under controlled perturbations. Perplexity is one family of such measures. | Predictable human prose can score like model prose; results depend on which model is used and the text’s length and subject. |
| Style and sequence features | Learns differences in phrasing, grammar, sentence-to-sentence consistency, or recurring discourse patterns. | These are tendencies, not unique fingerprints. Templates, technical genres, editorial standards, and individual writers may share such patterns. |
| Mixed-text localization | Estimates whether a whole document contains AI-assisted and human-written portions, sometimes highlighting likely spans. | Highlighting is an attribution by the model, not proof that a particular sentence had a particular origin. Scores may not mean “percentage of words written by AI.” |
| Watermark / provenance check | Looks for a signal intentionally embedded by a generator, or verifies attached provenance metadata. | Only works for supported schemes and intact signals; absence does not establish human authorship. Raw copied text often loses metadata. |
| Text/source matching | Searches a reference collection for identical or similar material. | Detects overlap or a match to stored material, not necessarily AI use. This is distinct from an authorship classifier. |

The term **perplexity** is often simplified as “surprise.” Informally, a low perplexity means that a particular language model considers the sequence relatively predictable; high perplexity means that model finds it less predictable. It is not a direct reading of a person’s thought process. A sentence such as a standard safety instruction can be highly predictable and still be wholly human-written. Different models can assign different likelihoods to the same sentence.

**Burstiness** has been used to describe variation in predictability or sentence patterns across a passage. Early detector explainers popularized it as a human-versus-AI contrast. It is not a universal detector feature, and it is not a writing prescription. “Vary sentence lengths to look human” is not a scientifically sound way to establish authorship. GPTZero’s own documentation says its early approach used perplexity and burstiness and that it moved to a deep-learning architecture in autumn 2023; its later system paper describes a supervised hierarchical classifier instead of a detector reducible to those two statistics [GPTZero product explanation](https://support.gptzero.me/articles/9585228410-how-do-i-interpret-burstiness-or-perplexity), [GPTZero system paper](https://arxiv.org/abs/2602.13042). The later paper is an arXiv preprint authored by people affiliated with the product; it is a useful description of the vendor’s method, not an independent audit of its claims.

### 13.2 GPTZero is not ChatGPT

**GPTZero** is a separate AI-text detection product; it is not a “ChatGPT zero mode,” and it is not a detector built into ChatGPT. OpenAI’s own experimental AI Text Classifier was discontinued in July 2023 because of its low accuracy. OpenAI’s launch disclosure gave results of 26% true positives and 9% false positives on its particular evaluation set and warned about short text, non-English text, predictable content, and calibration outside training data [OpenAI’s original announcement and discontinuation notice](https://openai.com/index/new-ai-classifier-for-indicating-ai-written-text/). Those numbers describe that discontinued 2023 classifier—not all current AI detectors and not ChatGPT itself.

GPTZero’s public 2026 technical report describes a **supervised, hierarchical, multi-task model**. At the top level, it predicts Human, AI, or Mixed. It describes finer categories under AI, including generated, AI-polished human text, and AI-paraphrased text, and it combines document-level classification with sentence-level outputs. In broad terms, this gives the system a way to represent mixed or edited material rather than forcing every document into only “all human” or “all AI.” The report describes training with human and generated text and evaluating robustness against multiple transformations. Its exact proprietary model, complete training corpus, operating thresholds, and external reproducibility are not available merely from reading the paper. Its benchmark performance claims are the authors’ reported results and need independent replication across future models and populations.

GPTZero’s output also needs careful interpretation. The company says an AI probability is a **classification estimate**, not a literal fraction of the words written by AI. A “mixed” category or span highlight is a model interpretation of patterns, not a verified edit history. Its own support material warns against treating sentence highlights as standalone proof. The product’s reported score should be understood using the current version’s documentation, not older articles that only describe its original perplexity/burstiness implementation.

### 13.3 Turnitin

Turnitin’s AI-writing product is separate from its similarity/plagiarism report. A similarity match asks whether submitted language overlaps with material in a comparison database; an AI-writing indicator estimates whether qualifying prose resembles text the classifier associates with AI generation. A zero similarity result and a high AI estimate can therefore coexist, and neither one establishes the other.

Turnitin’s public materials describe a workflow in which long-form writing is divided into overlapping text segments, sentences receive model scores in context, and the predictions contribute to a document-level estimate. Its model and report have been updated since launch; a 2024 product explanation describes model generations trained on specific AI and academic-writing data, plus an additional model for likely AI-paraphrased material. Current eligibility, languages, thresholds, and reporting may differ by product version and subscription. Consult [Turnitin’s current AI-writing model guide](https://guides.turnitin.com/hc/en-us/articles/28294949544717-AI-writing-detection-model) and [current Help Center requirements](https://helpcenter.turnitin.com/hc/en-us/articles/46468418712461-Why-can-t-I-see-the-AI-writing-detection-report), rather than relying on old screenshots or third-party summaries.

A Turnitin percentage describes what the product estimates about the text it actually processes, not a universal quantity of “AI authorship.” The system excludes material outside its qualifying-text rules, and its indicator can be unavailable when a submission does not meet requirements. Turnitin’s own public guidance has also withheld a precise score in a low range to reduce misinterpretation from false positives. Those are product-specific reporting choices, not proof that a score above a displayed threshold is infallible. The institution’s policy and the tool’s current documentation matter.

### 13.4 Copyleaks and Originality.ai

Copyleaks describes its system as a proprietary layered detector and publicly discusses features such as phrase frequency, grammar/parts-of-speech patterns, sentence-level analysis, and AI Logic explanations. Its **AI Source Match** feature, where available, points to matching content found elsewhere; that is a text-match function, not the same thing as an AI-origin classifier. The vendor’s descriptions are available in its [AI detection methodology FAQ](https://help.copyleaks.com/s/article/HowdoesCopyleaksAIDetectionwork6813c298c8eed) and [AI Logic documentation](https://docs.copyleaks.com/concepts/features/ai-logic/). Because the full model is proprietary, outsiders cannot infer exact feature weights or guarantee that an individual word or punctuation choice caused a particular result.

Originality.ai describes a classifier trained and evaluated on human, AI-generated, and mixed writing, with document-level estimates and sentence-level highlighting. Its public methodology notes that short text and new generation models create evaluation challenges; its help materials caution that a score alone does not prove AI use. See [Originality.ai’s description of its detection approach](https://originality.ai/blog/how-does-ai-content-detection-work) and its guidance on [human writing that receives an AI flag](https://help.originality.ai/en/article/human-written-content-flagged-as-ai-what-to-do-next-fa4sd3/). These are vendor sources, not independent replications.

### 13.5 Why platforms disagree

Two detectors can disagree on the same document because they may use different:

- training corpora, model families, labels, and definitions of “mixed” or “AI-assisted”;
- text-length limits, language handling, document segmentation, and preprocessing;
- decision thresholds, confidence calibration, and rules for suppressing low scores;
- coverage of generator versions, paraphrasers, genres, and writing tools;
- definitions of the output score—probability of a class, estimated proportion, or a model-specific confidence value.

The phrase “80% AI” is therefore not self-interpreting. One system may mean 80% confidence that the document belongs to an AI class; another may estimate the share of qualifying prose in a category; a third may present a calibrated label score that is not an authorship probability. Read that product’s own definition. Never compare detector percentages as if they were measurements on one shared scale unless an independent study has validated that comparison.

### 13.6 The practical boundary

Knowing the broad mechanics helps writers and reviewers understand why the systems can make mistakes. It does **not** create a reliable recipe for changing text so it will be classified as human. Advice that says to add typos, force varied sentence lengths, swap synonyms, insert anecdotes, use translation loops, or repeatedly scan until a score changes is not sound authorship evidence and can damage the writing. It is especially dangerous when it teaches a person to hide prohibited assistance. The productive use of this knowledge is to interpret flags cautiously, document a legitimate process, improve prose for readers, and check current disclosure rules.

---

## 14. How to revise AI-generated text into work you can stand behind

This section provides a direct, practical answer to “how do I humanize AI text?” The method is **not** to add artificial quirks or make a detector return a preferred label. It is to turn an unverified model draft into a piece of writing whose facts, reasoning, choices, and presentation you have actually reviewed and are willing to own. Where a class, employer, client, publisher, or platform restricts or requires disclosure of AI use, follow that rule; rewriting the text does not erase the assistance.

### 14.1 Establish what the model did

Start by identifying the contribution, as accurately as possible:

- Did the tool brainstorm topics, summarize supplied material, draft paragraphs, translate, edit grammar, restructure, or generate the argument itself?
- Which claims, examples, citations, and sentences came from the model?
- What external sources or notes were supplied to it?
- What does the applicable policy allow, and what disclosure is required?

Do not label all uses “proofreading” if the system generated substantive content. Do not overstate the AI’s role either: ordinary spelling correction is different from generating an analysis. Make a private process note if the task has academic, professional, legal, or publication requirements.

### 14.2 Rebuild the argument before polishing the prose

Read the whole draft and write, in your own words, a short outline of what it is trying to say. Include the thesis, reasons, evidence, limitations, and conclusion. If you cannot explain a sentence’s purpose, do not preserve it just because it sounds polished. Remove filler and unsupported claims; replace them only with evidence you can verify. If the model has supplied a source or citation, open the source and confirm that it actually supports the sentence.

A useful test is to hide the model draft and answer these questions yourself:

1. What is the main point I want this reader to take away?
2. Which parts are my own judgment, analysis, or experience?
3. What evidence justifies each factual claim?
4. Where am I uncertain or where does the source disagree?
5. What should the reader do or understand next?

Your outline may reveal that the model’s order is wrong, the thesis is too broad, or a conclusion is stronger than the evidence. Fix those issues before choosing synonyms or adjusting sentence rhythm.

### 14.3 Audit every claim

Treat generated factual text as a set of claims to check, not as verified information. For each important sentence:

- find and inspect a reliable source, ideally the primary source;
- verify names, dates, quantities, units, quotations, links, and the surrounding context;
- make sure the cited source says what the draft claims it says;
- check whether a generalization is supported by the source’s sample and limits;
- retain distinctions among fact, inference, opinion, and recommendation;
- delete invented citations and unsupported “research shows” language.

When no trustworthy source supports a claim, remove it, qualify it, or mark it for further research. Do not ask the same model that produced the assertion to confirm it as the only fact-check. Fluency and confident wording are not evidence.

### 14.4 Add personal knowledge only when it is real

A text becomes meaningfully yours through your actual choices and knowledge—not by asking a model to fabricate a “personal touch.” Add an experience, observation, preference, or example only if it is genuinely yours, relevant, and appropriate to share. If you do not have one, omit it. Do not invent a first-person anecdote, professional credential, emotional reaction, or lived experience to make AI prose seem authentic.

For analytical writing, the most valuable human contribution may be a decision rather than a story: which evidence matters, what assumptions to reject, which counterargument deserves attention, why a finding matters in this context, or what remains uncertain. State that contribution in your own terms and support it.

### 14.5 Adapt to the actual audience and situation

Choose the register based on the communication—not on a detector. Ask whether the reader needs a brief answer, a step-by-step explanation, a technical account, or a nuanced argument. Replace generic openings with the actual purpose. Use terms your audience understands, explaining specialized language where necessary. Retain technical precision when it matters. Shorten repeated claims, but do not erase needed context or caveats to make the prose sound punchier.

For a message, put the request or useful information where the reader can find it. For a report, make the evidence-to-conclusion chain explicit. For a personal note, use the words and level of warmth that feel true to you. For a scientific or legal document, do not trade precision for casualness.

### 14.6 Rewrite in passes, then compare

A sensible revision order is:

1. **Purpose and outline:** Does the piece answer the right question?
2. **Evidence and reasoning:** Are claims accurate and supported? Are alternatives and limits represented fairly?
3. **Organization:** Does each paragraph have a clear job? Is the order logical?
4. **Voice and audience:** Does the level of formality and directness fit?
5. **Sentence clarity:** Remove clutter, clarify references, and make agency explicit where appropriate.
6. **Proofreading:** Correct errors without introducing deliberate mistakes or forcing an artificial style.
7. **Source comparison:** Review the AI draft against your revision for dropped facts, caveats, or citations.
8. **Disclosure and citation:** Credit sources and describe AI assistance as required by the relevant rules.

Use track changes or a side-by-side diff. If a sentence has changed substantially, ask why. A change should solve a reader-facing problem or express a considered judgment—not merely make the wording less similar to the original.

### 14.7 A responsible prompt for revising an AI draft

> This is an AI-assisted draft. Help me revise it for **[audience and purpose]**. First, identify the central claim, supporting reasons, factual claims that need sources, and any unclear or unsupported statements. Do not invent facts, citations, personal experiences, or opinions. Do not optimize for AI-detector scores or claim that the result will be undetectable. Preserve all verified facts, quotes, numbers, names, citations, caveats, and uncertainty. Suggest a clearer structure and a conservative rewrite that fits **[tone/register]**. Show a change summary and flag every place where I need to supply evidence or make a judgment. I will review and approve the final text.

For more substantive assignments, use the model as a critic or tutor first—ask it to identify unclear reasoning or propose questions—then make the argument yourself. If the system drafts text, keep the draft, sources, and revision history when those records are useful or required. Never rely on the prompt alone to guarantee fidelity; verify the result.

### 14.8 What not to do

- Do not add spelling or grammar errors intentionally.
- Do not add slang, contractions, anecdotes, or first-person claims unless they fit and are true.
- Do not change wording with synonyms just to increase difference from an AI draft or a source.
- Do not remove citations, references, or attribution to influence a detector score.
- Do not use repeated detector scans as the definition of quality.
- Do not assume that a low score means the writing is human-authored or that a high score proves misconduct.
- Do not treat “passes detector X” as evidence that an institution’s policy has been followed.

These steps can produce worse prose, mask rather than correct unsupported content, and create a misleading account of the writing process. A legitimate revision can improve clarity and voice while leaving the text correctly identified as AI-assisted; that is not a failure of the editing task.

### 14.9 A full review checklist

Before using or submitting a revised AI-assisted text, ask:

- Can I explain the main argument without reading the generated draft?
- Have I checked every consequential factual statement against a source?
- Are citations real, relevant, and accurately represented?
- Did I remove material I do not understand or cannot support?
- Does each conclusion follow from the evidence?
- Are uncertainty and limitations intact?
- Are examples, personal observations, and first-person statements genuinely mine?
- Does this sound appropriate for the reader and the context—not just “more human” in the abstract?
- Is the AI assistance allowed, and do I need to disclose it?
- Have I retained the original and reviewed the final text against it?

If any answer is no, fix that issue before treating the draft as final.

---

## 15. Designing an AI system that revises text in a user-aligned way

This section translates the writing and detection research into a system design. The goal is not to teach a model to imitate detector-labeled “human text.” The goal is an assistant that understands the requested editorial change, preserves the author’s intended content, learns only the preferences the user has chosen to share, and makes consequential changes reviewable.

### 15.1 Define the task as constrained editing, not “humanization”

A useful machine-learning formulation is conditional editing:

- **Input:** source document `x`, an edit request `r`, optional surrounding context `c`, and user-selected style controls `s`.
- **Output:** revised document `y` and a review record `d` that describes the kinds of changes and any unresolved questions.
- **Objective:** improve the requested reader-facing qualities while satisfying a set of content, safety, and format constraints.

In compact form: `y = Edit(x | r, c, s, I)`, where `I` is the set of invariants that the edit must preserve. The invariants can include names, dates, quantities, negation, legal or technical terms, citations, quoted text, uncertainty, and claims the user has explicitly marked as fixed.

This is different from an unconstrained generation task such as “write a human-sounding article about topic T.” The original document must constrain the rewrite. The user’s intent is the target; the model’s generic writing prior is not.

### 15.2 A practical pipeline: understand, plan, edit, verify, present

A robust implementation can use the following stages. For smaller local models, stages can be combined, but their responsibilities should remain distinct in the design and tests.

**A. Intake and policy/context check**

Collect the user’s requested change, audience, genre, tone, scope (word, sentence, paragraph, or whole document), and hard constraints. If a request is underspecified, select a conservative default or ask one brief question. If the user explicitly asks to misrepresent authorship or evade a detector, do not switch the product into an evasion workflow; offer audience-focused editing and transparent process guidance instead.

**B. Build a source map**

Represent the source as units that can be checked: sentences, factual claims, entities, values, qualifiers, citations, and cross-references. A minimal ledger might look like this:

```text
C1: fares were reduced by 20% during the pilot [verified value: 20%]
C2: ridership rose by 8% during the same period [temporal relation: same period]
C3: the evaluation did not establish how much of the increase was caused by the fare reduction [causal caveat: mandatory]
Protected: 20%, 8%, pilot, evaluation; preserve C3's uncertainty and scope
```

This is not a guarantee of semantic understanding. It is a review aid. Exact-value checks are strong for numbers and protected strings; natural-language claims require semantic review and sometimes source checking. Keep the original alongside this ledger so the system can always compare the candidate with the input.

**C. Convert broad style requests into editable controls**

“Humanize” is too underspecified to be a good internal control. Translate it into a small set of explicit preferences, preferably chosen or confirmed by the writer:

```json
{
  "register": "conversational-professional",
  "directness": "high",
  "warmth": "moderate",
  "concision": "moderate",
  "technicality": "preserve-source-level",
  "point_of_view": "preserve",
  "rewrite_scope": "paragraph",
  "creativity": "low",
  "protected_spans": ["20%", "8%", "pilot"]
}
```

These are not universal measures of personality. They are transparent controls that can be changed by the user. A real writer may want a different register on a different day or in a different genre.

**D. Generate an edit plan before rewriting**

The plan should state the reader-facing problem and intended operation: “remove the repeated opening,” “put the finding first,” “soften this claim to match the evidence,” or “make the request direct.” It should also call out any uncertainty or fact that the model cannot verify. For low-risk proofreading, a one-stage edit may be enough. For a substantive rewrite, a small structured plan makes it easier to catch a mistaken interpretation before it spreads through the document.

**E. Edit locally by default**

Change the smallest region that solves the problem. A 2024 ACL style-transfer study, PEGF, explores identifying and editing selected spans rather than regenerating every token; it illustrates an engineering path for more localized control, though its benchmarks do not prove that all real-world edits will preserve meaning [Liu et al., 2024](https://aclanthology.org/2024.lrec-main.1328/). Local edits reduce the surface area for accidental drift and make a diff more informative. If a paragraph genuinely needs reordering, show that structural change separately from copy edits.

**F. Verify with independent checks**

Run deterministic tests first: protected span equality, number/date/entity comparison, citation retention, and document structure. Then use a semantic comparison as a fallible review signal for claims, scope, negation, modality, and causal language. If external factual accuracy matters, compare claims to sources rather than comparing only the rewrite to the model’s original draft. A second generation from the same model can repeat the same mistake; do not describe self-agreement as verification.

**G. Present the result as a proposal**

Display source and revision, a readable diff, a short change summary, and any unresolved verification tasks. Keep accept/reject, manual editing, undo, and restore available. Never quietly replace the only copy. The product should distinguish “the wording was edited” from “the claim was fact-checked.”

### 15.3 How can the model learn what a user likes?

The safest and clearest starting point is **explicit preference elicitation**, not hidden personality inference. Ask for a few concrete preferences—formal or conversational, concise or explanatory, warm or neutral—and let users revise them. Offer examples of the same sentence in two or three styles so the user can choose. This makes a preference legible and correctable.

Then allow **opt-in preference learning** from user actions. Useful signals include accepting a suggested edit, rejecting it, undoing it, or changing a phrase after acceptance. But behavior is ambiguous: a user may accept an edit to save time, reject an idea because of its factual content, or undo a change because it was too broad. One click is not a reliable personality label. The system should ask for lightweight feedback when helpful (“Too formal,” “Meaning changed,” “Keep my wording”) and treat preference updates as tentative.

A reasonable profile stores operational preferences, not a psychological portrait:

- preferred register for selected tasks;
- desired editing aggressiveness;
- terms and phrases to preserve;
- whether the user prefers explanations or just a diff;
- explicitly saved examples, if the user opted in.

Make each item inspectable, editable, exportable, and deletable. Keep the profile local where the product promises local storage. Do not silently infer sensitive traits, demographic identity, native-speaker status, emotional state, or stable personality from prose.

### 15.4 Few-shot examples, style embeddings, or fine-tuning?

Research offers several possible methods, each with trade-offs:

| Method | What it offers | Trade-offs and cautions |
|---|---|---|
| Natural-language instructions | Fast, no personal corpus required, simple preference controls. Reif et al. show instruction-based style transformations can work across studied tasks. | Instructions such as “be more human” are vague; the model may add content or apply a generic style rather than the writer’s voice. |
| A small set of user examples (few-shot prompting) | Gives the model concrete evidence of chosen register and phrasing. | Examples can be unrepresentative, topic-specific, or too short; more examples do not guarantee better personalization. Keep them opt-in and private. |
| Explicit style feature profile | Makes preferences inspectable, such as formality, directness, average paragraph size, or contractions. | Feature counts do not capture a whole voice; overfitting to counts can create a caricature and can change meaning. |
| Learned style/authorship embedding | Compresses recurring patterns into a representation that can condition a model. TinyStyler (EMNLP Findings 2024) is a research example of few-shot style transfer using authorship embeddings. | Requires suitable training data and careful evaluations; may encode topic, genre, or identity proxies along with style. Research performance is task- and corpus-specific. |
| Fine-tuning or adapters | Can make repeated editing behavior more consistent for a well-defined, permissioned task. | Requires enough high-quality, authorized examples, maintenance, privacy controls, and regression tests. A fine-tuned model can still drift or overgeneralize. |
| Retrieval of user-approved examples | Lets a system condition on relevant examples without permanently modifying model weights. | Retrieval can expose private text if not carefully scoped; an example’s topic may be mistaken for its style. Give users control over which examples are eligible. |

A survey of more than 100 neural style-transfer papers emphasizes the central technical difficulty: style and content are not cleanly separable in natural language, and evaluation must consider style transfer, meaning preservation, and fluency together [Jin et al., 2022](https://aclanthology.org/2022.cl-1.6/). The model cannot reliably extract “just the voice” as if ideas, genre, register, and word choice were independent sliders.

Two newer findings caution against overpromising style imitation. TinyStyler reports that a small authorship-embedding model can perform competitively on its evaluated style-transfer benchmarks [Horvitz et al., 2024](https://aclanthology.org/2024.findings-emnlp.781/); this is evidence that specialized approaches can be useful, not that any model can faithfully reproduce any writer. A 2025 EMNLP study over more than 400 authors and several genres finds that few-shot LLMs align more readily with structured formats such as news and email than with informal blogs and forums, and that more examples yield limited gains in some settings [Wang et al., 2025](https://aclanthology.org/2025.findings-emnlp.532/). The design implication is to let users select a tone they want, not promise perfect imitation of their entire personality from a few samples.

### 15.5 Training data and learning signals

If building or fine-tuning a model, optimize on **good editing decisions**, not on detector labels. A responsible training/evaluation collection could include permissioned examples of:

- a source sentence, a specific editing request, and an accepted revision;
- multiple candidate revisions with writer preference labels and reason codes;
- protected facts, qualifiers, and citations that must remain unchanged;
- examples where the correct action is to ask a question or leave ambiguous wording alone;
- genre, audience, language variety, and chosen tone controls;
- harmful failure labels such as invented fact, dropped caveat, changed stance, fabricated personal detail, or over-editing.

Use clear consent and data governance. Do not assume that a user’s text can be used for training because it was processed by the product. For a local-first tool, prefer local preference storage and permissioned evaluation; keep user drafts and model weights out of public commits. Avoid training labels such as “GPTZero says human” or “detector score decreased.” Those labels teach the system to mimic a measurement and can reward distortions rather than good writing.

Preference optimization can help choose among alternatives, but only if the preference target is defined. If raters consistently prefer a more confident or polished sentence, the model may learn to erase uncertainty. Annotation instructions must explicitly value fidelity, calibrated claims, source accuracy, and the writer’s chosen tone. Include disagreement and abstention labels; human raters may reasonably disagree on style.

### 15.6 Candidate generation and ranking

For a high-stakes or broad rewrite, a system can generate a small number of distinct **editorial** options: conservative, more concise, or warmer/direct. A ranker can compare each option against explicit criteria:

1. Does it preserve every required claim and qualifier?
2. Did it introduce unsupported information?
3. Does it fit the selected audience and tone?
4. Is the requested edit actually visible?
5. Is it fluent and coherent in context?

If any candidate fails a hard factual constraint, reject it before ranking for style. The ranker should not optimize a detector score or ask a detector to guide token selection. Human preference is useful as a final selection signal, but it cannot repair a missing fact check. When confidence is low, show alternatives or ask the writer instead of pretending there is one correct voice.

### 15.7 Evaluation for a real product

A model release should be evaluated on **paired source-and-revision examples** that preserve the actual constraints of editing. Use separate scores for:

- **Content fidelity:** claim-level entailment, contradiction, omission, additions, negation, modality, quantity, and causal relations.
- **Protected-span accuracy:** exact preservation for user-marked text, names, dates, values, units, URLs, and citations.
- **Style-control success:** whether writers recognize the requested register, directness, warmth, or concision in the output.
- **Fluency and readability:** whether readers can understand the text without unnecessary complexity.
- **Voice preference:** whether the writer prefers the revision and whether they feel represented by it.
- **Editing burden:** how much correction, undo, or manual repair is required after generation.
- **Transparency and control:** whether users can identify changes, recover drafts, and remove saved style examples.

Evaluate each dimension separately. A model must not compensate for a fabricated citation with a high style score. Include difficult cases: multiple values in one sentence, a “not” with a long scope, a claim with “may” or “up to,” quotations, mixed sources, technical language, translated prose, short messages, formulaic genres, and text where the appropriate response is “I need more information.” Have representative writers review their own material where feasible.

Automatic similarity, fluency, or style classifiers can support triage but are imperfect proxies. Research on style transfer has repeatedly noted that a system can score well on a style classifier while weakening content, and can score well on lexical overlap by copying the input instead of carrying out the requested transfer. Human judgments are expensive and may disagree, so use structured rubrics and report uncertainty rather than replacing review with one opaque “human score.”

### 15.8 A small design specification for this project

For a local editor, an initial safe implementation could be:

1. Replace a generic “humanize” command with a small selector for **Clearer**, **More concise**, **Warmer**, **More direct**, and **Keep my voice**.
2. Let the user set audience/context and editing strength; default to conservative edits.
3. Pass the current selection, necessary nearby context, and protected spans to the local model, not more of the document than required.
4. Ask the model for a rewrite plus a short list of intended changes and any ambiguity; do not request a detector score.
5. Run exact protected-span and document-structure checks locally; flag mismatches for review.
6. Show the diff and preserve undo/history; require the user to accept substantive edits.
7. Store only explicit, user-approved style preferences on device; make them inspectable and deletable.
8. Test with synthetic fixtures for names, values, negation, uncertainty, citations, mixed prose, and interruption handling before using real drafts.

This design matches the repository’s local-first approach, protected-fact checks, diff, and document history. It also bounds the ambition: a small local model may be effective at local edits and explicit tone controls without claiming to infer or reproduce an entire person.

### 15.9 Example: understand “how they like it” without guessing

Suppose a user selects **Warm and direct**, says the reader is a customer, and asks for clarity. The system should not infer the user’s identity from their draft. It can offer two revisions using those controls, explain the differences, and learn that the user chose the shorter version for this task. It should not permanently infer “this person always wants short emails” from one action. If the user explicitly says “remember that I prefer short, direct customer emails,” then store that preference in an inspectable profile.

In other words, “know how they like it” should mean **ask, observe explicit feedback, remember only with permission, and make correction easy**. It should not mean secret authorship profiling, scraping private writing, or adopting a detector’s idea of what a human sounds like.

---

## 16. Conclusions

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

12. **Adam, G. A., et al. (2026).** “GPTZero: Robust Detection of LLM-Generated Texts.” [arXiv:2602.13042](https://arxiv.org/abs/2602.13042). A vendor-authored preprint describing GPTZero 5.0’s hierarchical Human/AI/Mixed classification, sentence-level tasks, and robustness evaluation. It is not an independent audit; performance claims should be read as the authors’ reported evaluation results.
13. **GPTZero Support Center.** “How do I interpret burstiness or perplexity?” [https://support.gptzero.me/articles/9585228410-how-do-i-interpret-burstiness-or-perplexity](https://support.gptzero.me/articles/9585228410-how-do-i-interpret-burstiness-or-perplexity). Product documentation noting that the original statistical method is historical and that GPTZero moved to deep learning in autumn 2023.
14. **Turnitin (2024).** “AI writing detection: What academic leaders need to know as technology matures.” [https://www.turnitin.com/blog/ai-writing-detection-what-academic-leaders-need-to-know-as-technology-matures](https://www.turnitin.com/blog/ai-writing-detection-what-academic-leaders-need-to-know-as-technology-matures). Vendor explanation of segmentation, sentence scoring, and reporting at that time; product versions may change.
15. **Turnitin Guides.** “AI writing detection model.” [https://guides.turnitin.com/hc/en-us/articles/28294949544717-AI-writing-detection-model](https://guides.turnitin.com/hc/en-us/articles/28294949544717-AI-writing-detection-model). Current vendor documentation; check the page for version-specific scope and eligibility.
16. **Copyleaks Help Center.** “How does Copyleaks AI Detection work?” [https://help.copyleaks.com/s/article/HowdoesCopyleaksAIDetectionwork6813c298c8eed](https://help.copyleaks.com/s/article/HowdoesCopyleaksAIDetectionwork6813c298c8eed), and “AI Logic.” [https://docs.copyleaks.com/concepts/features/ai-logic/](https://docs.copyleaks.com/concepts/features/ai-logic/). Vendor descriptions of selected signals and explanatory features, not full disclosure of proprietary model internals.
17. **Originality.ai.** “How Does AI Content Detection Work?” [https://originality.ai/blog/how-does-ai-content-detection-work](https://originality.ai/blog/how-does-ai-content-detection-work). Vendor-authored overview; its claims should be distinguished from independent detector evaluations.
18. **OpenAI (2023).** “New AI classifier for indicating AI-written text.” [https://openai.com/index/new-ai-classifier-for-indicating-ai-written-text/](https://openai.com/index/new-ai-classifier-for-indicating-ai-written-text/). Original announcement includes the retirement notice for OpenAI’s experimental classifier and its specific evaluation limitations.

19. **Jin, D., Jin, Z., Hu, Z., Vechtomova, O., & Mihalcea, R. (2022).** “Deep Learning for Text Style Transfer: A Survey.” *Computational Linguistics*, 48(1), 155–205. [https://doi.org/10.1162/coli_a_00426](https://doi.org/10.1162/coli_a_00426). Review of more than 100 papers; covers task definitions, methods, datasets, and evaluation challenges.
20. **Reif, E., Ippolito, D., Yuan, A., Coenen, A., Callison-Burch, C., & Wei, J. (2022).** “A Recipe for Arbitrary Text Style Transfer with Large Language Models.” *Proceedings of ACL 2022*, 837–848. [https://aclanthology.org/2022.acl-short.94/](https://aclanthology.org/2022.acl-short.94/). Studies instruction-based style transfer and evaluates style strength, semantic preservation, and fluency.
21. **Horvitz, Z., Patel, A., Singh, K., Callison-Burch, C., McKeown, K., & Yu, Z. (2024).** “TinyStyler: Efficient Few-Shot Text Style Transfer with Authorship Embeddings.” *Findings of EMNLP 2024*, 13376–13390. [https://aclanthology.org/2024.findings-emnlp.781/](https://aclanthology.org/2024.findings-emnlp.781/). Research system for few-shot style transfer; results apply to its evaluated data and tasks.
22. **Wang, Z., Tripto, N. I., Park, S., Li, Z., & Zhou, J. (2025).** “Catch Me If You Can? Not Yet: LLMs Still Struggle to Imitate the Implicit Writing Styles of Everyday Authors.” *Findings of EMNLP 2025*. [https://aclanthology.org/2025.findings-emnlp.532/](https://aclanthology.org/2025.findings-emnlp.532/). Evaluates few-shot style adaptation across structured and informal genres; findings are dataset-, model-, and language-specific.
23. **Liu, P., Wu, L., Wang, L., Guo, S., & Liu, Y. (2024).** “Step-by-Step: Controlling Arbitrary Style in Text with Large Language Models.” *Proceedings of LREC-COLING 2024*, 15285–15295. [https://aclanthology.org/2024.lrec-main.1328/](https://aclanthology.org/2024.lrec-main.1328/). Studies staged, local-span style editing and evaluates target style, content preservation, and fluency.

### Citation note

The detector and humanizer field changes rapidly. Before using a numerical finding in policy, publication, or a high-stakes decision, consult the primary paper, confirm the tested system version and population, and distinguish false-positive rate, true-positive rate, accuracy, and calibration. Do not transfer a result from an older detector version or a narrow benchmark to an individual writer without additional evidence.


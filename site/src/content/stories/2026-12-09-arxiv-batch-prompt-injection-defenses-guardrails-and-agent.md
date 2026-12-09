---
id: "e128b93acb79b600"
title: "arXiv batch: prompt-injection defenses, guardrails, and agent attack benchmarks"
summary: "A batch of arXiv preprints posted the same day targets LLM security. Proposed defenses include dense-embedding prompt filters, step-by-step reasoning guards for tool-using agents, activation steering to suppress indirect injection, and LoRA-tuned small guardrail models. Attack papers cover visual poisoning of multimodal RAG, texture attacks on vision-language-action robots, and backdoors in fine-tuned multimodal models. Microsoft's TAMAS benchmarks adversarial risk in multi-agent systems. Most results are preprint-stage, not production-validated."
score: 51
tier: "notable"
tags: ["safety", "agents", "rag", "research"]
builder_relevant: true
date: 2026-12-09T05:00:00Z
cluster_size: 12
sources:
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2612.11742"
    tier: 2
    type: "lab"
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2612.12436"
    tier: 2
    type: "lab"
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2605.21609"
    tier: 2
    type: "lab"
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2601.22240"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2612.12682"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2612.13048"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2612.13226"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2612.12638"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2612.12639"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2502.10803"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2511.05269"
    tier: 2
    type: "lab"
  - name: "arXiv cs.AI"
    url: "https://arxiv.org/abs/2609.36570"
    tier: 2
    type: "lab"
takeaways:
  - "Guardrail work favors cheap embedding filters and in-model steering"
  - "Indirect prompt injection is the common target across agent defenses"
  - "TAMAS offers a public benchmark for multi-agent adversarial risk"
---

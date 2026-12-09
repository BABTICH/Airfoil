---
id: "85cab9599b18579a"
title: "arXiv unlearning papers target evaluation gaps and quantized models"
summary: "Five arXiv preprints on machine unlearning focus on measurement and robustness rather than new methods alone. One proposes decoupled-subtraction unlearning for text sequences to avoid degrading general tasks; others argue multimodal benchmarks inherit text-only protocols, that checking only the final model misses a stability gap, that unlearning can weaken in quantized llama.cpp copies, and offer a benchmark for association-level unlearning in contrastive encoders."
score: 51
tier: "notable"
tags: ["research", "safety", "models"]
builder_relevant: true
date: 2026-12-09T05:00:00Z
cluster_size: 5
sources:
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2612.12945"
    tier: 2
    type: "lab"
  - name: "arXiv cs.CL"
    url: "https://arxiv.org/abs/2610.19613"
    tier: 2
    type: "lab"
  - name: "arXiv cs.LG"
    url: "https://arxiv.org/abs/2612.13291"
    tier: 2
    type: "lab"
  - name: "arXiv cs.LG"
    url: "https://arxiv.org/abs/2612.13071"
    tier: 2
    type: "lab"
  - name: "arXiv cs.LG"
    url: "https://arxiv.org/abs/2603.26316"
    tier: 2
    type: "lab"
takeaways:
  - "Unlearning effects may not survive quantization in released llama.cpp copies"
  - "Multimodal unlearning benchmarks inherit text-only evaluation protocols"
  - "Decoupled-subtraction method aims to limit general-task degradation"
---

---
tags: [vision]
updated: 2026-12-12
---
# Abstraction stack: vibe to binary

| Level | What it is | Who writes it | Is it captured? |
| --- | --- | --- | --- |
| **Vibe** | Being human together, the feel of a room | Nobody; it happens | No, and we keep it that way |
| **Language** | Spoken word, and physical language: hands, gesture, sign | People | Only with consent: call transcripts, hand signals through [[Hardware - light, salvage, one-of-ones]] |
| **Social code** | Pseudocode that mediates between human intention and the agents | People, by talking; agents help phrase it | Yes: in ledgers ([[Ledgers - air, conscious, unconscious]]) |
| **Agent code** | Rust, or whatever the runtime is written in (Python for v0) | Agents (the [[Runner]] is one) | Yes: the repository |
| **Machine code** | Compiled instructions | Compilers | Automated |
| **Binary** | Ones and zeros | The machine | Automated |

## The two seams that matter
1. **Language to social code.** A person says "if someone says hello, I say it's me". The line reads back `when someone.says "hello" then I.say "it's me"` and waits for "I accept". Nothing becomes code without the person hearing it back first.
2. **Social code to agent code.** Social code is small on purpose: rules, events, actions, scales, layers. Agents implement the actions (`ledger.write`, `WE.remind`) in real code, and the runtime never lets social code do anything an action does not allow. See [[Social Code v0#What social code may not do]].

## Physical language
Language is not only speech. Thumb-to-finger contact is already a vocabulary in the [[Axioms]] (index = focus, middle = konflict, ring = connection, pinky = agreement). Reading hands needs hardware, and hardware has to meet the guardrails: light rather than radio, salvaged rather than new. See [[Hardware - light, salvage, one-of-ones]].

## Why v0 is Python, not Rust
Speed of iteration and a zero-dependency test suite the cheap models can run. The ledger engine and the lore chain are the first candidates for a Rust rewrite once their behaviour is pinned by tests. The tests carry over; the language underneath can change. That is the point of the stack.

# Eval harness
> Authority: informational    Tier: 1    Status: draft

A tiny manual eval (3-5 tasks) is part of Tier 0 (see [../scope.md](../scope.md) and [../roadmap.md](../roadmap.md)). The full harness below is Tier 1.

Risk: LLMs have seen ~no Keel. The PoC must show that strict uniform rules plus diagnostics let agents succeed anyway. Task set (~10): build a counter; add a filter; fix an a11y diagnostic; rename a state variable everywhere; add a theme; change layout; fix a type error; add a derived value; refactor a duplicated handler into an action. Each has an automated success check. Compare against plain HTML/CSS/JS. Metrics: success rate, turns to green, tokens, diagnostics encountered.

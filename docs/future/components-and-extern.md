# Components and extern (design stubs)
> Authority: informational    Tier: 2    Status: draft

## Components (stateless first)
```keel fragment
(component :name TodoItem
  (param :name todo :type Todo)
  (param :name on-delete :type Action)
  (HStack :gap 2
    (Checkbox :label (field todo text) :bind (field todo done))
    (IconButton :label "Delete" :icon (sym trash) :on-click on-delete)))
```
Typed props, compile-time inlining, `Action` params substituted at the use site. Local state later via the row-scope mechanism. A standard library of components (Card, Modal, Tabs, Form) written in Keel is the long-term proof of expressiveness.

## `extern` boundary
A typed, visible hole for things outside the guardrails (third-party widgets, canvas, fetch):
```keel fragment
(extern :name Chart :module "./chart.js"
  (param :name data :type (List Point))
  (param :name title :type Str)
  (event :name on-select :payload (Record :index Int)))
```
Checked like a primitive; `inspect` marks it "extern, internals unchecked"; `check` notes every extern use. Reserve the keyword and Decl class now.

You are doing a small programming task in a language that is new to you: **Keel**, a strictly typed UI language written as S-expressions (`.keel` files) that compiles to a web page. You have not seen it before, so learn it from the documentation.

## Where things are
- Your workspace: `{{workspace}}`. Work only there; do not change anything outside it.
- The Keel command line: `{{keel}}` (run `{{keel}} help`). Always use this exact path. It reads and writes files inside the directory you run it from (or the one you pass with `--root`), so run it from the workspace.
- Documentation: `{{kit}}/docs` (start with `{{kit}}/docs/README.md`; the language is in `docs/language/`, the commands in `docs/agent-interface.md`). Some links in it point to files that are not part of your copy; ignore them.
- Examples: `{{kit}}/examples` (if it has any files).
- Do not look for other Keel files or for the Keel source code on this machine. Using the documentation and the command line is the point of the exercise.

## Rules
- Edit `.keel` files however you find best: with the `keel` operations (`patch`, `insert`, `remove`, `move`, `write`) or with an editor or shell. Say which you used.
- The file must pass `keel check` when you are done. You may run `keel build` too.
- Do not write HTML, CSS or JavaScript by hand.

## Your task
{{task}}

## When you are done
Reply with a short report:
1. **Result:** what you changed, and whether `keel check` is clean.
2. **Confusion:** every moment you were unsure, had to guess, or went down a wrong path, and what resolved it.
3. **Docs and messages:** anything in the documentation or in the tool's messages that was missing, misleading or wrong.
4. **Wishes:** anything you wished the tool did (be concrete).
5. **How you edited:** which commands you used to change the file.
6. **Language ceilings:** anything you could not express in Keel, or only in an awkward, repetitive or indirect way (for example something you wanted to write once but had to write several times). Say what you wanted to write.

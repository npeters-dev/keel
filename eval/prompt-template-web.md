You are doing a small programming task: build or change a small web page with plain HTML, CSS and JavaScript.

## Where things are
- Your workspace: `{{workspace}}`. Work only there; do not change anything outside it. The main file is `index.html`; scripts and styles may be separate files in the workspace.
- Use only HTML, CSS and JavaScript: no libraries, no frameworks, no build tools, no network access. Use classic scripts only (`<script src="app.js"></script>`, no ES modules), so the page also works when `index.html` is opened from a file.
- `node` is installed. There is no browser, but `{{web}} smoke` loads the page in a DOM, runs its scripts, and prints script errors and what is on the page (title, headings, buttons, inputs, text). Run it from the workspace. You may also write your own checks.
- Labels: the label of a button is its visible text, or its `aria-label` if it shows only an icon; the label of a text input is its `aria-label`. When the task says a control is labelled exactly something, that is the text a script will look for.
- Do not look for other web pages or for this exercise's files on this machine.

## Your task
{{task}}

## When you are done
Reply with a short report:
1. **Result:** what you changed and how you checked it.
2. **Confusion:** every moment you were unsure, had to guess, or went down a wrong path, and what resolved it.
3. **Wishes:** anything you wished the tools did (be concrete).
4. **How you edited:** which commands or tools you used to change the files.
5. **Difficulties:** anything that was awkward, repetitive or error-prone to write in HTML, CSS or JavaScript for this task.

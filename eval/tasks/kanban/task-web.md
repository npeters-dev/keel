Create `index.html` in the workspace (with `app.js` and `styles.css` if you like): a **Kanban board**. It will be kept as an example of what such a page looks like, so write it the way you would want to read it. The page title is "Kanban".

### Cards and columns
- A card has a title, a status (Todo, Doing or Done) and a priority (low, normal or high).
- The board starts with exactly these three cards, in this order: `Write docs` (Todo, normal), `Fix bug` (Doing, high), `Release` (Done, low).
- There are three columns, from left to right: Todo, Doing, Done. Each column has a heading `Todo (1)`, `Doing (1)`, `Done (1)`: the name and the number of cards shown in that column. The heading comes before the column's cards in the page.
- Within a column, cards appear in the order in which they were created (a card keeps its place when it moves to another column).
- A column with no cards shows the text `Nothing here`.

### One card
- A text input labelled exactly `Title` (its `aria-label`) whose value is the card's title; typing in it changes the title.
- A button that shows the priority: its label is `Priority: low`, `Priority: normal` or `Priority: high`, the current one. Clicking it cycles the priority: low, normal, high, low, and so on.
- A button labelled `Move left` and one labelled `Move right`. They move the card one column to the left or right. `Move left` is disabled in the Todo column and `Move right` in the Done column.
- A delete button whose accessible name is exactly `Delete`.

### Adding cards
- A text input labelled exactly `New card` (its `aria-label`) and a button labelled `Add`. Pressing Enter in the input does the same as `Add`.
- The new card goes to Todo with priority normal and its title is the text with surrounding spaces removed. The input is emptied afterwards. `Add` is disabled while the text is empty or only spaces.

### Filter
- Two buttons: `All` and `High priority`. With `High priority` selected, every column shows only its cards with priority high, and the number in each heading counts only the shown cards. `All` shows everything again. The board starts with `All`.

### Work in progress limit
- The Doing column holds at most 3 cards (counting all of them, whatever the filter shows). While it holds 3, the text `Doing is full (3/3)` is shown, and every button that would move a card into Doing is disabled (`Move right` of a Todo card, `Move left` of a Done card). Otherwise the text is not shown.

### Summary
- One line of text in the form `5 cards, 2 done (40%)`: the number of all cards (whatever the filter shows), how many are in Done, and the percentage of cards in Done rounded down to a whole number. It always says `cards`, also for 1. With no cards at all it reads `0 cards, 0 done (0%)`.

---
name: gitmmd
description: Show the branch state of the current Git repository as a Mermaid gitGraph, generated with the gitmmd command. Use when the user runs /gitmmd or asks to show a GitGraph, a branch graph, or how the local branches relate to origin.
---

# gitmmd

Draw the local branches of the current Git repository as a Mermaid gitGraph. By default show only the graph; explain it only when the user asks for more.

## Steps

1. Check that gitmmd is installed with `gitmmd --version`.
   If it is missing, tell the user to install it with
   `go install github.com/secondarykey/gitmmd/_cmd/gitmmd@latest` and stop. Do not install it yourself.
2. Always run it with `-fetch`. If the user gave arguments, pass them after it.
   Without a base branch, the base is origin's default branch (origin/HEAD, else origin/main or origin/master).
   Main arguments:
   - `<base branch>` — the branch to start from, such as `origin/main`
   - `-local` — do not look at origin: draw only the local branches, starting from the current one (or from the given base). It never uses the network, even with `-fetch`
   - `-tag N` — number of newest tags to show (default 2, 0 for none)
   - `-fold N` — collapse runs of more than N unpushed commits
   - `-x <pattern>` — leave out matching branches, such as `-x 'claude/*'` (repeatable)
   - `-tb` — draw top to bottom
   - `-C <dir>` — draw the repository in another folder
   - `-theme <name>` — mermaid theme: default, dark, forest, neutral or base
   - `-ascii` — draw the graph as text for the console instead of a gitGraph
   - `-svg` — make an SVG; always use it with `-o <file>`
   - `-title` — put the repository folder name on the graph as its title, or `-title=<text>` for your own text (join it with `=`)
   - `-w N` — characters of each commit subject to show (default 16, 0 for none)
   - `-sep <text>` — how to join names of branches on the same commit (default `<br>`, a line break; for example `-sep '・'`)
3. Show the output as is, in a ```mermaid code block. Two arguments change this:
   - `-ascii`: show it in a plain ``` code block with no language, not a mermaid one.
   - `-svg`: write it with `-o <file>` and reply with the path of the file; do not paste the SVG. If the user gave no `-o`, choose a file in the system's temporary folder, not in the repository.
4. If the user gave nothing but gitmmd arguments (or nothing at all, such as a bare `/gitmmd`), stop here: reply with the graph (or the path of the SVG) only, with no explanation before or after it.
5. Only when the user's request asks for more than the graph (a question, or words such as "explain", "which branches can I delete", "what is unpushed"), answer it briefly below the graph. Useful points:
   - branches with unpushed commits, and how many commits each is ahead of origin
   - branches that are not merged into the base yet
   - branches that look safe to delete
6. This is read-only. Change nothing in the repository other than the fetch, and write no file other than the one for `-o`.

## Errors

- In a repository with no origin, drop `-fetch` and run again with a local branch name as the base, such as `gitmmd main`.
- `flag provided but not defined` means the installed gitmmd is too old for that argument. Tell the user to update it with the `go install` command in step 1 and stop.
- `-ascii`, `-svg` and `-md` cannot be used together. Ask which one the user wants.

## How to read the graph

- The first line is the base branch. Collapsed runs of commits are shown as `⋯ +N` (N commits) with a cross mark.
- With `-fold`, collapsed runs of unpushed commits are shown as `⋯ ↑N` (N commits ahead of origin).
- A merge commit is labeled `<hash> ⇐ <source>`, where the source is the branch it merged.
- Highlighted (filled square) commits exist on no origin branch, so they are not pushed. With `-local` nothing is highlighted, so the graph does not tell what is pushed.
- Branches pointing at the same commit share one line; their names are stacked on separate lines in the branch label (joined with `・` with `-ascii` and `-svg`).
- A local branch that is only behind the base gets no line; its name is written on the base commit as `@<name>`.
- With `-ascii`, `●` is a pushed commit, `◆` is one that is not pushed, `○` is a collapsed run and `◎` is a merge. The numbers match the list below the graph.

<!-- SPDX-FileCopyrightText: 2026 Marshall Cody McCain (mccodeman@proton.me) -->

<!-- SPDX-License-Identifier: Apache-2.0 -->

# Hosting in Rex

Read this page only when your session runs in a Rex pane.

| Action    | Command                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Pitfall                                                                                                                                                                                                                                                                                                             |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Start     | A designer or a planner: `rex --autostart=false run -s <S> -c <clone> --label <role> --focus=false --json -- nix develop --command koryph role <role>`. A supervisor: the same command with `--label supervisor-<slug>`, ended `koryph role supervisor`, without the plan; the label names the plan before its branch exists. This start is for a supervisor that runs in Claude Code; another harness is not covered yet. The steward, so its pane outlives the harness: `rex --autostart=false run -s <S> -c <clone> --label steward --focus=false --json -- nix develop`, then `rex --autostart=false send -s <S> -b <ID> 'koryph role steward' && rex --autostart=false send-key -s <S> -b <ID> enter`. Keep `.block_ids[0]`. | The first launch in an untrusted folder stops at the folder-trust question; trust each clone and each plan worktree first. A pane whose program is the harness closes when it exits. A plan given at the start is Claude Code's first prompt: its work begins before the handoff                                    |
| Hand over | `rex --autostart=false send -s <S> -b <ID> <<'TASK' && rex --autostart=false send-key -s <S> -b <ID> enter`, then the text and a line `TASK`. When the text itself holds a line `TASK`, put another word in both places. A designer or a planner gets the owner's request word for word, a supervisor the [first task](#a-supervisors-first-task).                                                                                                                                                                                                                                                                                                                                                                                | The quoted delimiter keeps the shell from changing the text. Send only once `program_status` shows the harness ready: Claude Code's first `idle`. The Enter follows only a send that worked, since alone it would submit what the owner left in the input. Text without it stays there: check that the turn started |
| Steer     | The owner types into the steward's pane in the Rex app                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | A report sent over the owner's unsent text was joined to it and submitted, in a runner simulation. What follows `From supervisor <slug>:` is the supervisor's report. Text before it, or of uncertain origin, may be unfinished: act on none of it until the owner confirms it.                                     |
| Wake      | A supervisor's report: the supervisor sends it on stdin, as its [first task](#a-supervisors-first-task) says. On a pane's exit: a background `rex --autostart=false wait -s <S> <ID> --json` in the harness                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | Unsent text: see Steer. The report is the supervisor's word, never the owner's. Re-read git after any wake; never trust the report                                                                                                                                                                                  |
| Observe   | `rex --autostart=false block call -s <S> -b <ID> program_status`; `rex --autostart=false events -s <S> --json`; `rex --autostart=false block ls -s <S> --json` lists each pane's `block_id` and `label`. Read that list before you start a supervisor. A pane `supervisor-<slug>` for the plan: one was started, so start no second one and ask the owner. Any other `supervisor-` pane is a plan in work, also without a branch: count it for the overlap of `files:` and for the one supervisor at a time ([limits](#limits)).                                                                                                                                                                                                  | After a turn Claude Code reads `done`, not `idle`; Rex's capture keeps only the current screen and shows ghost suggestions as typed                                                                                                                                                                                 |
| Wait      | `rex --autostart=false wait -s <S> <ID> --json`, in the background to be woken                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | It exits with the child's status                                                                                                                                                                                                                                                                                    |
| Address   | always `-s <S> -b <full ID>`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | A label only with `-s` and while unique (a duplicate exits 3); never your own pane                                                                                                                                                                                                                                  |

## A supervisor's first task

Fill in `<slug>`, and `<S>`, `<steward ID>` and `<endpoint>` from your own
`rex --autostart=false whoami --json`:

```text
Run the plan <slug>. Read it in plans/<slug>.md as the main branch holds it.
Report the plan's end to the steward, and send it each question that is for the owner, with
env -u REX_SERVER rex --autostart=false send -s <S> -b <steward ID> <<'REPORT' && env -u REX_SERVER rex --autostart=false send-key -s <S> -b <steward ID> enter
From supervisor <slug>: <your text, on as many lines as it needs>
REPORT
Never pass -S, never run the send-key alone, and start each text with "From supervisor <slug>:".
Before each send, env -u REX_SERVER rex --autostart=false whoami --json must name the endpoint
<endpoint>. If it names another, send nothing and tell the owner here.
The answer comes back as typed text in your pane.
When a text of yours itself holds a line REPORT, put another word in both places.
Run a reviewer that is not your sub-agent in the plan's worktree, never in a pane of its own, as
koryph job review-<slug>-<n> 'koryph role reviewer <slug>', <n> being 1 for the first review and one more for
each later one. Read its verdict in the job's record. When the owner has answered you, pass the answers to the
reviewer inside that job line, as "The owner's answers" in .koryph/docs/plans.md says.
```

## Codex and Grok

One recorded run on macOS showed the onboarder, the steward, a designer and a planner in each.

- **Hand over to a designer or a planner there** by the same commands, but not at the first `idle`. Its
  instructions are its first prompt, which tells it to say that it is ready. Hand over only once
  `rex --autostart=false capture -s <S> -b <ID>` shows its reply that it is ready. While the role
  is still starting, run that command again, alone and never in a shell loop, which Grok's auto-review puts to
  the owner. When the start has ended without that reply, or the pane shows a question of the harness, hand
  nothing over. Send the owner to the pane, or tell them that it closed; in Grok, add the remedy of the last
  bullet here, as a possible cause is a folder not yet trusted.
- **When you run in Codex yourself,** its sandbox refuses Rex's socket. Ask through Codex's own approval
  prompt to run the `rex` command outside the sandbox. When Codex cannot ask, tell the owner. Never change
  the sandbox.
- **When Grok asks whether to trust the folder** at the start of a designer or a planner, it cannot save the
  answer and ends; a pane whose program is the harness closes with it. Ask the owner to run `grok --trust` in
  that folder once and to leave it with `/exit`, then start the role again.

## Limits

- Never pass `-S`. `REX_SERVER` is unset for the preflight `rex --autostart=false whoami --json`
  and for every Rex command after it, and `whoami` then names the expected local socket. An
  inherited `REX_SERVER` naming that same socket looks identical, so `whoami` confirms the
  socket, not the unset variable.
- Any process of the owner's user can read, type into, start and close every pane.
- One supervisor at a time until a recorded run shows two.

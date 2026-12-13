# Keep selected Erlang first on acceptance PATH

Slug: acceptance-preserve-selected-erlang
Model: not applicable — PATH lookup order depends on fixed directory lists, not on a workflow with state.
Acceptance:
- .kogen/intents/acceptance-preserve-selected-erlang/acceptance.feature
- features/steps/acceptance-preserve-selected-erlang__steps.js
- features/steps/acceptance-preserve-selected-erlang__driver/resolve.cjs

The acceptance world builds the PATH of every child process in `basePath()` of test/acceptance/support/world.js. For the `ex-app` fixture the directories of the selected Mix and Erlang currently come after the directory of Python. When Python lives in a system directory that also holds a different Erlang, the fixture's Mix process runs on that system Erlang and Elixir cannot boot. The change makes the `ex-app` fixture resolve its selected compatible Mix, Elixir and Erlang ahead of conflicting system tools even when Python comes from that same system directory, while Python, shell utilities, hidden-program projections, tool overrides and non-Elixir fixtures keep their current behavior. It is test infrastructure only: no CLI behavior, project configuration, setup proposals, protected driver or existing expectation changes, and no machine-specific path or version pin is added. The regression uses a simulated system directory and simulated selected tools, so it needs no real second Erlang installation. The existing scenarios at spec/features/01-project-setup.feature lines 44 and 126 and all project checks run unchanged.

## Decisions
- The `ex-app` fixture honors the selected compatible Mix, Elixir and Erlang ahead of conflicting system tools even when Python comes from that same system directory: the order of the discovered Elixir/Erlang directories and Python's directory is exchanged. (decision: D1, round 1) (evidence: test/acceptance/support/world.js) (source: request)
- The change is confined to `basePath()` ordering: tool overrides stay first, hidden-program projection still applies to every entry including the selected directories, and non-Elixir fixtures still receive no Elixir directories. Python, shell utilities and the existing wrappers keep resolving as before. No setting, flag or fallback is added. (decision: D2, round 1) (evidence: test/acceptance/support/world.js) (source: request)
- The regression drives the real `AcceptanceWorld` in an isolated Node process with a simulated system directory (python3, a shell utility, Mix and an older Erlang) and a simulated selected directory (Mix and a newer Erlang), and observes by running the simulated `mix`, which itself calls `erl` through the resulting PATH. The wrong-runtime control observes the old order (system directory first) through the same observation and reports the system runtime. (decision: D3, round 1) (evidence: features/steps/acceptance-path-hide-binaries-preserve-shell__driver/path.cjs; features/steps/acceptance-path-hide-binaries-preserve-shell__steps.js; test/acceptance/support/world.js) (source: request)
- The new asynchronous step carries its own `{timeout: -1}`; the new files have no hooks, no comments, no child-process or wrapper deadline and no machine-specific path or version pin; every runtime name in the fixture is a simulated label. (decision: D4, round 1) (evidence: features/steps/acceptance-path-hide-binaries-preserve-shell__steps.js) (source: request)

## Source comparison
- Addressed: Python's directory ahead of the selected Erlang makes the ex-app Mix process use the system Erlang; scenario "The selected Mix and Erlang win over system ones that share Python's directory" shows the selected runtime resolving and a control shows the old order resolving the system runtime.
- Addressed: preservation of Python (python3 wrapper and a utility living in the system directory), tool overrides, hidden-program projections and non-Elixir fixtures; one scenario each, including the case where the system directory holds both Python and the Elixir tools.
- Addressed: no real second OTP is required; the system directory and the selected tools are simulated in a temporary directory.
- Addressed: the two existing scenarios and all project checks are the existing suite and checks; no acceptance step re-runs them.
- Omitted by request: CLI behavior, project configuration, setup proposals, protected drivers and existing expectations stay as they are. The earlier hidden-tools fix addressed a different case and stays.

## Tests
- The selected Mix and Erlang resolve ahead of system ones that share Python's directory, with a wrong-runtime control: acceptance.feature scenario through the real world PATH in an isolated process (regression)
- Python wrapper, tool override, hidden program and non-Elixir fixture keep their behavior: one scenario each in the same feature (regression)
- The two existing ex-app init scenarios at spec/features/01-project-setup.feature lines 44 and 126 and all configured checks: run unchanged by the project suite (existing)

## Feasibility
- The driver needs Node, POSIX /bin/sh and the suite's Cucumber module resolution from test/acceptance/node_modules; the repository's `AcceptanceWorld` is loaded with only Cucumber registration stubbed. Local scratch runs: on the unchanged world three scenarios fail (selected, override, hidden) and two preservation scenarios pass; with the corrected order all five pass; six wrong orderings each fail their named scenario. The observer controls below accept the simulated selected-first order and reject the system-first order.
- evidence: {"id":"selected","kind":"observer","inputs":[".kogen/intents/acceptance-preserve-selected-erlang/acceptance.feature"],"observers":["features/steps/acceptance-preserve-selected-erlang__steps.js","features/steps/acceptance-preserve-selected-erlang__driver/resolve.cjs"],"checks":[{"name":"good","command":"node features/steps/acceptance-preserve-selected-erlang__steps.js selected good \"$(printf 'erl=otp-29\\nmix=selected-mix otp-29\\npython3=wrapper-python\\nkogen-util=system-util')\"","exit":0,"output":""},{"name":"bad","command":"node features/steps/acceptance-preserve-selected-erlang__steps.js selected bad \"$(printf 'erl=otp-29\\nmix=selected-mix otp-29\\npython3=wrapper-python\\nkogen-util=system-util')\"","exit":1,"output":"observation rejected\n"}]}

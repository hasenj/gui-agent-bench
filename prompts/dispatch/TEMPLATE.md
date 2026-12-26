# Dispatch Prompt Template (Adding a New Framework)

Use this template when running a new framework (`<FRAMEWORK>`) on `<APP>` (`csvlens`, `splittrip`, or `regexlab`) in an isolated git worktree.

```markdown
You are participating in an independent, blind cross-platform GUI benchmark. Build the desktop application specified in `prompts/<APP>.md` inside `runs/<FRAMEWORK>/<APP>/` using **<FRAMEWORK_DISPLAY_NAME> (`<PACKAGE_OR_VERSION>`)**.

### Strict Fairness & Isolation Rules
1. Use **ONLY public documentation** (<PUBLIC_DOC_URLS>, and standard language package caches).
2. **NEVER read or access any local framework checkouts or directories outside this git worktree** (except standard package/build caches).
3. If using Go, always run Go commands with `GOWORK=off`.
4. Maximum **3 compile/visual/runtime fix iterations** after initial implementation.

### Build, Verify & Measure
1. Read `prompts/<APP>.md` and implement `<APP>` cleanly in `runs/<FRAMEWORK>/<APP>/`.
2. Compile a native release build, run unit/UI tests, and if the framework supports built-in headless PNG screenshot capture without stealing desktop focus or external browser/WebDriver harnesses, save `screenshots/<FRAMEWORK>/<APP>/light.png` & `dark.png` and visually inspect them (otherwise record `headless_self_verified: false` honestly).
3. Run `./scripts/measure-run.sh <FRAMEWORK> <APP>` (or record the exact schema below) to write `runs/<FRAMEWORK>/<APP>/BENCH_RESULT.json` with:
   `framework`, `version`, `app`, `compiled`, `iterations`, `cold_build_sec`, `incremental_build_sec`, `binary_size_bytes`, `project_disk_bytes` (measured immediately after build, before removing untracked build artifacts), `loc` (non-empty source lines excluding lockfiles), `headless_self_verified`, `tests_passed`, `screenshots`, `notes`.
4. Remove compiled binaries / untracked build folders before committing; commit source code, lockfiles, `BENCH_RESULT.json`, and any screenshots on this branch.
```

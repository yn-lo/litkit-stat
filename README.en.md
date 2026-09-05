# gostats

[简体中文](README.md) | English

[![Go Reference](https://pkg.go.dev/badge/github.com/yn-lo/gostats.svg)](https://pkg.go.dev/github.com/yn-lo/gostats)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go Version](https://img.shields.io/badge/Go-1.26-blue)

A statistical testing library and CLI for nursing and clinical research in Go. Its core contract is a **structured result** (`Result` JSON) for AI consumption. It ships two artifacts: a pure-computation library (`stats/`, in-process import) and a JSON stdin/stdout CLI (`cmd/gostats/`) for non-Go tools and AI agents.

> Statistical-correctness red line: p-values and degrees of freedom are always computed by upstream libraries (gonum / insyra / fisherexact); no hand-written approximation formulas. When assumptions fail, the library degrades automatically and explains why.

---

## Table of Contents

- [Feature Overview](#feature-overview)
- [Installation](#installation)
- [Quick Start (CLI)](#quick-start-cli)
- [Input](#input)
- [Output](#output)
- [Library Usage](#library-usage)
- [Architecture & Sources](#architecture--sources)
- [Testing & Gate](#testing--gate)
- [Test Datasets](#test-datasets)
- [Roadmap (Not Yet Implemented)](#roadmap-not-yet-implemented)
- [License](#license)

---

## Feature Overview

| Category | Tests | Source |
|---|---|---|
| Two-sample | Student's t (equal var) · Welch t · paired t · one-sample t | insyra |
| Two-sample | Mann-Whitney U · Wilcoxon signed-rank | insyra |
| Multi-sample | One-way ANOVA · Kruskal-Wallis H | insyra |
| Categorical | Chi-square independence (r×c) · Fisher's exact (2×2) | gonum / fisherexact |
| Correlation | Pearson · Spearman · Kendall τ-b | insyra |
| Distribution/Desc | Lilliefors normality · two-sample KS · descriptives (Mean/Median/SD/IQR) | self-implemented (published approx.) / gonum |
| Decision chain | `Analyze`: normality check → t-test or auto-fallback to Mann-Whitney | — |

## Installation

As a library:

```bash
go get github.com/yn-lo/gostats
```

## Quick Start (CLI)

```bash
go build -o gostats ./cmd/gostats

./gostats --data testdata/datasets/glucose_two_groups.csv
echo '{"columns":[[6.2,6.6,7.1],[8.1,8.8,9]]}' | ./gostats --test ttest
./gostats --data testdata/datasets/bp_before_after.csv --test paired --report md
./gostats --version
./gostats --help
```

`--test` choices: `analyze` (default) / `ttest` / `welch` / `paired` / `mwu` / `wilcoxon` / `anova` / `kruskal` / `chi2` / `fisher` / `pearson` / `spearman` / `kendall` / `lilliefors` / `ks`.

## Input

**Two entry points (pick one)**: `--data <file.csv>`, or pipe JSON on stdin (used when `--data` is absent).

**Three CSV shapes (auto-detected)**:

- **Wide**: one column per group (all numeric) → two-sample / paired / correlation
- **Long**: two columns `group,value` → multi-group tests (anova/kruskal)
- **Contingency**: all-numeric matrix (row×col counts) → chi2/fisher
- A first row containing a non-numeric cell is treated as a header; otherwise the first row is data.

**Two stdin JSON shapes**:

```json
{"columns": [[1,2,3],[4,5,6]]}
{"groups": {"A":[1,2,3], "B":[4,5,6]}}
```

Per-test input requirements are fully documented in `--help` (minimum sample sizes, equal-length requirements, 2×2 constraints, etc.); violations yield exit code 2 with `{"error":"..."}`.

## Output

**`--report json|md|csv`** (default `json`), all written to stdout (redirectable to file), no files generated:

| Format | Content |
|---|---|
| `json` | Single-line structured JSON: `Test` / `Statistic` / `DoF` / `P` / `EffectSize` / `CI` / `EffectSizes` / `Stats` / `Checks` / `Note` |
| `md` | Publication-style Markdown report: standard notation line (e.g. `t(38) = -3.093, p = 0.004`) + numeric table + assumption checklist |
| `csv` | Result table (Excel / paper table ready) |

Failures emit `{"error":"..."}`. Exit codes: `0` success / `2` input error / `3` engine missing / `1` internal error.

## Library Usage

```go
import "github.com/yn-lo/gostats/stats"

res, err := stats.Analyze(x, y) // normal → t-test; non-normal → Mann-Whitney fallback
res, err = stats.OneWayANOVA(group1, group2, group3)
```

`litkit` consumes the library in-process via a `replace` directive.

## Architecture & Sources

- `stats/`: pure computation, no network/file/process dependencies (math + the source libraries only).
- `cmd/gostats/`: I/O layer (CSV/JSON parsing, rendering, exit codes).
- Source attribution (verified against pkg.go.dev): t-tests/MWU/Wilcoxon/ANOVA/Kruskal/correlations ← insyra; chi-square/descriptives ← gonum; Fisher ← fisherexact; Lilliefors/KS p-values are self-implemented approximations (honestly stated in `Note`, validated against textbooks/R). 95% CIs, effect sizes and group statistics are passed through to `CI`/`EffectSizes`/`Stats` per the "don't drown upstream output" rule.
- Phase 2: the R engine runs as a subprocess with JSON protocol only; cgo-embedded R is forbidden.

## Testing & Gate

```bash
go test ./stats/ ./cmd/gostats/   # textbook-dataset oracle tests
bash .harness/constraints/gate.sh # full gate (gofmt/build/lint/vet/test/cover/arch/vuln)
```

The R-oracle comparison is skipped automatically when R is unavailable.

## Test Datasets

`testdata/datasets/` ships 8 realistic nursing/clinical datasets (see `testdata/README.md`); `testdata/results/` holds real CLI run outputs for manual review.

## Roadmap (Not Yet Implemented)

- Phase-2 R engine: Shapiro-Wilk, survival analysis (Cox/KM/competing risks), SEM/CFA, Bayesian (brms/Stan)
- Two-way ANOVA, repeated-measures ANOVA, Friedman (insyra has APIs but not yet validated against R oracle; not exposed per red line)
- Chi-square goodness-of-fit, descriptive CIs
- Publication-grade statistical plots (ggplot2)

## License

[MIT](LICENSE) &copy; 2026 yn-lo
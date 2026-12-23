# gostats

[简体中文](README.md) | English · [Go API](https://pkg.go.dev/github.com/yn-lo/gostats/stats) · [MIT](LICENSE)

Go tools for nursing and clinical research. The library and CLI provide statistical analysis, structured JSON and single-test Markdown/CSV reports. Use a JSON configuration to select metrics, generate editable Word tables and render SVG or PNG figures. See the [roadmap](.harness/specs/design/roadmap.md) for remaining work.

## Quick start

Use Go 1.27.5 or newer. The CSV example contains synthetic data.

```sh
go build -o gostats ./cmd/gostats
./gostats --data testdata/two_groups.csv
echo '{"columns":[[6.2,6.6,7.1],[8.1,8.8,9]]}' | ./gostats --test welch --report md
./gostats --help
./gostats --version
```

Import `github.com/yn-lo/gostats/stats` and check the error returned by `stats.Analyze(x, y)`. One-sample t and descriptive statistics are also available from Go.

## Publication tables and figures

```sh
./gostats --config examples/baseline.json --data examples/baseline.csv --report html --out baseline.html
./gostats --config examples/baseline.json --data examples/baseline.csv --report docx --out baseline.docx
./gostats --config examples/paired.json --data examples/paired.csv --report svg --out paired.svg
```

Edit [baseline.json](examples/baseline.json) or [paired.json](examples/paired.json) to select variables, group order, decimal places and summary formats. HTML previews both outputs. DOCX contains the table. Use `--report paper --out combined.docx` to embed the plot. Choose `style.preset` of `journal_compact` for dense tables. Use `--template baseline` to print an editable plan. PNG supports `--font` for a local TTF, TTC or OTF with the needed glyphs. Use a new output path for each export. Omit `--report` to inspect JSON results.

## Reproducible reports

Run `./gostats --config examples/change.json --data examples/paired.csv --report bundle --out report.zip`. Supply `--font` for Chinese labels if needed. This exports the plan, engine versions, numerical results, Word document, HTML preview, Markdown table and any requested figure. Keep the input separately. Individual observations may be visible in the figure.

The change and forest plans compare changes across groups. The paired plan tests each group separately. With `examples/items.csv` use the correlation, regression or scale plans for a Pearson matrix, ordinary least squares or internal consistency and Bartlett's sphericity test. The matrix plans require complete cases. Review assumptions and the comparison family before interpreting any p-values.

## Single-test inputs and analysis

- Supply either `columns` (one array per column) or `groups` (a map of group names to observations, sorted by name). Paired tests and correlations require two aligned columns. Empty groups, null observations, non-finite values and extra groups are rejected.
- For CSV, use `--format auto|wide|long|table`. An all-text first row is a header. Use long for numeric group IDs without a group header. Numeric data defaults to wide. Contingency tables use rows in CSV and columns in JSON.
- `--test` supports analyze, ttest, welch, paired, mwu, wilcoxon, anova, kruskal, chi2, fisher, pearson, spearman, kendall, shapiro and ks. The default JSON Result is documented in the [API specification](.harness/specs/reference/api.md). Use `--report md` or `--report csv` for a report. Errors use JSON and exit codes 1 (internal), 2 (input or undefined result) or 3 (unavailable method or engine).
- Since 0.1.0 the default for two independent groups has changed. Analyze checks each group with Shapiro–Wilk (3–5000 observations), then uses Welch t unless either p<0.05 triggers Mann–Whitney U. Use ttest for pooled Student t. Lilliefors is unavailable. Recompute historical KS and automatic analyses using the original data.
- All-tied Mann–Whitney, zero-difference Wilcoxon and zero within-group variance ANOVA return errors. Pearson and Spearman require at least three pairs. Pearson/Spearman Fisher z intervals require four. Describe requires two observations.

## Verification

Run `go test ./...`, then `.harness/constraints/gate.ps1` on Windows or `bash .harness/constraints/gate.sh` on Linux/macOS. Tests always compare stored R results. Rscript optionally enables live comparisons. See the [toolchain](.harness/specs/conventions/process.md) and [reference cases](.harness/constraints/oracle/README.md).

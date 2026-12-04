# identifier

A Gear that validates and parses identifiers and codes: mainland resident ID numbers, unified social credit codes, organization codes, payment card numbers, IBAN, SWIFT BIC, VIN and freight container numbers. Each operation takes a batch of up to 1000 values and returns one result per value: `valid`, the `problems` found, the `normalized` form and the parts the value encodes. An invalid value is a normal result, not an error.

- Contract: [`contract/openapi.yaml`](contract/openapi.yaml). Manifest: [`gear.yaml`](gear.yaml).
- Cases every implementation must pass, whatever its language: [`tests/cases/`](tests/cases/).
- Go: `github.com/ZhijieGears/identifier`; `identifier.New()` implements the generated `gen.Handler`, so launchpad calls it in process or, through `gen.Client`, remotely with the same signatures.
- On its own: `gear-identifier serve --socket PATH` or `--port N`; `/healthz`, `/manifest`, and the `Gear-Timeout` header from [gearkit](https://github.com/ZhijieGears/gearkit).

No models, data packages, services or other Gears are needed. Region codes are checked at province level (the first two digits); full six-digit administrative division tables change every year and belong in a data package if a project needs them.

## How each check is done

Every candidate was run against the shared cases, then timed on them. Only candidates that agree with every case are eligible; among those, the faster one wins.

| Operation | Chosen | Candidates and why not |
| --- | --- | --- |
| Resident ID | own code | `issue9/webfilter` gb11643 v0.9.0 and `sleagon/chinaid` v0.4.2 do not check the birth date or the region (13/17 cases). `guanguans/id-validator` v1.3.0 agrees with all cases but takes about 500 times as long (2.1 MiB and 15 900 allocations per batch of 17: it loads its region table on every call) |
| USCC | own code | `issue9/webfilter` gb32100 does not check the organization code inside (6/7) |
| Organization code | own code | no Go library checks GB 11714 on its own |
| Payment card | own code | `issue9/webfilter` luhn accepts an empty value and 21 digits (6/8); `vdlbk/mimir` v0.10.0 rejects valid cards of issuers it does not know (5/8) |
| IBAN | `jbub/banking` v0.8.0 | all three agree with every case; jbub is 8–12 times as fast as `mavolin/standards` v1.0.2 and `vdlbk/mimir` and allocates nothing |
| BIC | own structure check, country table from `mavolin/standards` v1.0.2 | `mavolin/standards` bic accepts the user-assigned country XX (7/8); `jbub/banking` swift rejects valid codes: 8-character codes, digits in the institution code (5/8) |
| VIN, container | own code | no Go library |

All candidates are MIT; `code.pfad.fr/swift` (EUPL) was not considered.

## Measurements

Go 1.27.2, Intel i5-12450H, Linux 7.0, performance power mode; `bench/run.sh`, 6 runs per round, two rounds one after the other. Time is per batch of all the cases of the file (`ns`). Raw output: [`bench/results/`](bench/results/); the comparison: [`bench/compare/`](bench/compare/), a module of its own so the candidates are not dependencies of the Gear.

| Batch | Candidate | Round 1 | Round 2 | Allocations |
| --- | --- | --- | --- | --- |
| Resident ID, 17 | own | 2 643 | 3 016 | 400 B, 17 |
| | issue9/webfilter | 295 | 308 | 0 |
| | guanguans/id-validator | 1 307 000 | 1 526 000 | 2.1 MiB, 15 900 |
| | sleagon/chinaid | 381 | 426 | 0 |
| USCC, 7 | own | 1 025 | 1 135 | 80 B, 5 |
| | issue9/webfilter | 861 | 922 | 0 |
| Payment card, 8 | own | 1 012 | 1 071 | 80 B, 5 |
| | issue9/webfilter | 130 | 134 | 0 |
| | vdlbk/mimir | 387 | 382 | 136 B, 7 |
| IBAN, 8 | vdlbk/mimir | 6 017 | 4 676 | 2.1 KiB, 109 |
| | mavolin/standards | 4 784 | 4 205 | 1.3 KiB, 38 |
| | jbub/banking | 531 | 491 | 0 |
| BIC, 8 | mavolin/standards | 320 | 297 | 0 |
| | jbub/banking | 197 | 174 | 0 |

Within a round the spread is 1–16 %; between the two rounds the same code moved by up to 22 %. Differences smaller than about a quarter are not evidence. The own checks build the whole result (normalized form, parts, problems) while the libraries return only a verdict, so their times are not comparable with the libraries'; the faster libraries are wrong on some cases and were not eligible. A check costs microseconds per batch, far below the cost of the HTTP call around it, so no rewrite is planned.

Measure again when a candidate releases a new version or a new library appears.

## Versions

Releases are tagged `vX.Y.Z`. The contract follows semantic versioning; a breaking change of the contract is a new major version.

## License

Apache-2.0.

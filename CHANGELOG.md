# Changelog

The list of commits in this changelog is automatically generated in the release process.
The commits follow the Conventional Commit specification.

## [0.6.1] - 2026-12-17

### 🚀 Features

- Pin internal workflows (#115)
- Pin Taskfile version (#114)
- Add --output-bytes to hash-data for SHAKE (#113)
- Updated minimal required go version and deps (#112)
- Add kms tasks for encode/decode and sign-certificate (#103)

## [0.6.0] - 2026-11-30

### 🚀 Features

- Updated crypto-broker-client-go lib (#111)
- Updated library and fixed typo (#108)
- Updated library & updated sign and verify commands (#106)
- Adjust version management in Taskfile and add default task (#98)
- Updated crypto-broker-client-go lib (#94)
- Updated go mod version and all dependencies (#93)

### 🐛 Bug Fixes

- Apply README to new stress test options (#99)
- Adjust server step in CI workflow (#102)
- Display descriptor for encrypt-data command (#95)
- Fixed file naming (#92)

### 💼 Other

- Raw key bytes + PKCS8 (#109)
- Fix otel logger (#104)
- Implemented signData and verifyData commands (#96)

### 🚜 Refactor

- Stress tests (#107)

## [0.5.0] - 2026-08-26

### 🚀 Features

- Upgrade client-go (#91)
- Implement otel context propagation (#87)
- Upgrade go to version 1.27 (#90)
- SLSA level 3 adjustments (#89)
- Added encrypt and decrypt commands (#78)
- Bump go version to 1.26.6 (#88)

### ⚙️ Miscellaneous Tasks

- Remove OCM variable (#85)

## [0.4.1] - 2026-08-03

### 🚀 Features

- Upgrade client-go to v0.4.1 (#84)
- Upgrade packages (#83)
- Handle cicruit breaker errors (#69)

### 🐛 Bug Fixes

- Make uid in Dockerfile configurable (#82)

## [0.4.0] - 2026-07-24

### 🚀 Features

- Upgrade packages (#79)
- Guide how to compare benchmarks (#74)
- Upgrade go version to 1.26.5 (#77)
- Improve Dockerfile for multi-arch builds (#75)
- [**breaking**] Renaming around hash and sign (#73)
- [**breaking**] Updated crypto-broker-client-go and adjusted code to it (#68)

### 🐛 Bug Fixes

- Change Taskfile argument parsing, use goroutines for concurrent requests (#76)
- Limit create-github-app-token permissions (#64)

### 💼 Other

- Update hash command (#65)

### ⚙️ Miscellaneous Tasks

- Update Alpine in Dockerfile (#67)

## [0.3.1] - 2026-06-08

### 🚀 Features

- Update package versions (#62)

## [0.3.0] - 2026-06-08

### 🚀 Features

- Update golang version from 1.26.3 to 1.26.4 (#61)
- Updated crypto-broker-client-go lib to latest, updated code accordingly (#60)
- Add license check (#57)
- Updated version command (#58)
- Add version sync check workflow (#56)

### ⚙️ Miscellaneous Tasks

- Change input name due to upstream change (#55)

## [0.2.3] - 2026-05-13

### 🚀 Features

- Implemented benchmark assertions (#51)
- Add dependabot config (#50)

### 🐛 Bug Fixes

- Pass token as input for changelog generation (#54)

### 🚜 Refactor

- Adjust workflow files (#53)

## [0.2.2] - 2026-04-24

### 🐛 Bug Fixes

- Adjust docker release permission (#49)

## [0.2.1] - 2026-04-24

### 🚀 Features

- Implemented git sha and git tag injection during build time (#45)
- Log profile used for signing certificate in Run method (#41)
- Use hash tagged actions, fix lint issues (#38)
- Updated go deps & updated minimal required go version (#42)
- Add workflow lint (#39)

### 🐛 Bug Fixes

- Adjust permissions for docker release, add GitHub release stage (#48)
- Adjust workflow permissions (#46)
- Refactor workflow lint action (#43)
- Adjust permissions for nightly workflow (#44)

### 💼 Other

- Added golangci lint  (#40)

### 🚜 Refactor

- Replace marshalled JSON responses with direct response logging in command handlers (#37)

### ⚙️ Miscellaneous Tasks

- Update actions to latest versions for Node 24 support (#36)

## [0.1.1-rc1] - 2026-03-26

### 🚀 Features

- Add new release workflow (#35)

## [0.1.1-rc0] - 2026-03-23

### 🚀 Features

- Add nightly security scan (#33)
- Updated all direct and transitive dependencies (#34)
- Updated test cases updated lib (#32)
- Updated go version to latest (#29)
- Log health check status in response (#27)
- Updated workflow so it displays details of server binary (#24)
- Updated crypto-broker-client-go lib version (#25)
- Updated Taskfile & created .env.example file (#23)
- Added step that runs benchmarks with server in FIPS mode (#21)
- Implemented e2e benchmarks, updated commands, linted code, defi… (#19)
- Updated library to latest version (#18)
- Updated OTEL package, updated Taskfile, introduced new dep (#17)
- Updated crypto-broker-client-go reference, created fake endpoint logic (#15)
- Add workflow for generating binary during release (#9)
- Changed RunE -> Run & PreRunE -> PreRun (#7)
- Add health check test to Taskfile (#10)
- Updated crypto-broker-client-go lib & adjusted code (#6)
- Add health command to check broker server status (#4)
- Updated crypto-broker-client-go library (#5)

### 🐛 Bug Fixes

- Update Dockerfile (#31)
- Adjust binary name (#30)
- Adjust env file and Taskfile (#28)

### 💼 Other

- Service version & name fix (#26)
- Updated Taskfile by adding vars related to OTEL (#16)
- Introduced otel tracing in cli (#13)

### 🚜 Refactor

- Adjust Docker image generation (#12)
- Adjust Task setup (#8)

## [0.1.0] - 2025-12-02

### 🚀 Features

- Adjust workflow files and remove local config files  (#1)
- Changed to new workflow for ghcr upload (#2)
- Initial commit

### 🐛 Bug Fixes

- Adjust task test-sign to new path (#3)
- Updated .gitignore

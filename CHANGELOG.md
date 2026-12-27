# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.14.2](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.14.1...v0.14.2) (2026-12-27)


### Performance

* **cache:** scale sqlite batch writes ([067e055](https://github.com/thedavidweng/monarchmoney-cli/commit/067e055a174ec35cb689e35968617df1609b006a))

## [0.14.1](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.14.0...v0.14.1) (2026-12-27)


### Documentation

* **agents:** trim always-loaded context and cap its size ([#142](https://github.com/thedavidweng/monarchmoney-cli/issues/142)) ([962c1a5](https://github.com/thedavidweng/monarchmoney-cli/commit/962c1a52e8bfa63ccbd47d18f3ce40e3ed471375))

## [0.14.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.13.2...v0.14.0) (2026-12-25)


### Features

* add Cobra shell completion, command groups, examples, flag completions ([dba40ae](https://github.com/thedavidweng/monarchmoney-cli/commit/dba40ae46d747ac7788ccf1bafaa026252305faa))
* add goals, investments, trends, balance-at, and enrich existing queries ([019cb86](https://github.com/thedavidweng/monarchmoney-cli/commit/019cb86282d04a6c8d27d7639e4839807cc370f5))
* add household domain (profile, members, preferences) ([9fad448](https://github.com/thedavidweng/monarchmoney-cli/commit/9fad448ec074553e6a941bf192a9f1e75bb09142))
* add household domain (profile, members, preferences) ([43e2250](https://github.com/thedavidweng/monarchmoney-cli/commit/43e225014e811aa4d9cb4c472bad43a10e6f2937))
* add interactive MFA support and env var bindings for login ([40e7e86](https://github.com/thedavidweng/monarchmoney-cli/commit/40e7e86d48baf22cb314e72f2c6cccca41dc8932))
* add merchants domain (list, show, rename, delete) ([f27b8d7](https://github.com/thedavidweng/monarchmoney-cli/commit/f27b8d790249e16ae7e1f2fbef8772ce94b4aec8))
* add merchants domain (list, show, rename, delete) ([255839b](https://github.com/thedavidweng/monarchmoney-cli/commit/255839b3c935665dad013e4e0629a2a0f4cc432e))
* add monarch butterfly ASCII art to startup ([98bd7a1](https://github.com/thedavidweng/monarchmoney-cli/commit/98bd7a1e8c5f8dacfab6b46ac3260983d6df84ab))
* add monarch hledger backup for regenerating plain-text ledger ([51d418d](https://github.com/thedavidweng/monarchmoney-cli/commit/51d418d6d4172e0998b042262e355e4d106557ef))
* add reports domain (report data, saved reports) ([a12e713](https://github.com/thedavidweng/monarchmoney-cli/commit/a12e7130594a4098be31a67c2e136669e54ff3cb))
* add reports domain (report data, saved reports) ([72a2cd9](https://github.com/thedavidweng/monarchmoney-cli/commit/72a2cd9e62cbcc81ed0f20cffcb336bee052b7bc))
* add shell completion generation to Homebrew cask ([fba91e0](https://github.com/thedavidweng/monarchmoney-cli/commit/fba91e0fccae01c427e2d8f7d3fb2b433f52ff44))
* add transaction rules, splits, bulk-categorize, advanced filters, and spending summary ([4aa9ad3](https://github.com/thedavidweng/monarchmoney-cli/commit/4aa9ad3a99ab4bb9fda79553810cb352e931121b))
* add upload endpoints and live endpoint verification ([8562288](https://github.com/thedavidweng/monarchmoney-cli/commit/8562288e14c5e91f648ef4157be8d2cc3d689ba5))
* add Windows platform support ([8d9d974](https://github.com/thedavidweng/monarchmoney-cli/commit/8d9d97444e73ad7bca58a844caaa9f10f12b2fca))
* add XDG_STATE_HOME support on Linux with legacy fallback ([2d2c3fd](https://github.com/thedavidweng/monarchmoney-cli/commit/2d2c3fd63870b4e74aa5040444d741f77e2e1144))
* align GraphQL operation names with official Monarch API and add missing endpoints ([31fa52b](https://github.com/thedavidweng/monarchmoney-cli/commit/31fa52b23a767d88e1a5c2c78ffd091258e24e7b))
* align with CLI fleet standard ([55ce9fd](https://github.com/thedavidweng/monarchmoney-cli/commit/55ce9fdf3c0f6b7fc055c1b910b56bee9b0e4905))
* close mcp-server parity gaps (debt, rule reorder, sync health, whoami, stream review, goal contributions) ([#60](https://github.com/thedavidweng/monarchmoney-cli/issues/60)) ([5f1ab1b](https://github.com/thedavidweng/monarchmoney-cli/commit/5f1ab1b7a9acaca72e969c7bfebe8396aa67dc74))
* complete go rewrite of monarchmoney-cli with full capability coverage and security features ([dbad114](https://github.com/thedavidweng/monarchmoney-cli/commit/dbad1148d89a76111f59eae493ef0484d9972860))
* complete missing Phase 4 read capabilities (institutions, attachments, search) ([4083eff](https://github.com/thedavidweng/monarchmoney-cli/commit/4083eff0ded84bb64eb37f31c2a58f542cfa631f))
* complete missing Phase 5 mutations (manual accounts, history upload, tx create/split, budget reset) ([a23eb5a](https://github.com/thedavidweng/monarchmoney-cli/commit/a23eb5a6ec960513ad5d95cf0f77bb5f3e2190fb))
* complete Phase 1 - Project Foundation ([c321ce1](https://github.com/thedavidweng/monarchmoney-cli/commit/c321ce112bdf3250a37c471f7bd977413b642e63))
* complete Phase 10 - Hardening & v1.0 (docs, tests, tree freeze) ([6e8ff20](https://github.com/thedavidweng/monarchmoney-cli/commit/6e8ff20eedd968e8b8dd50e0cb032634ad577fe9))
* complete Phase 2 - Auth & GraphQL Client ([92f72dd](https://github.com/thedavidweng/monarchmoney-cli/commit/92f72dd116e4e0e5590e826edea1cd80a1b535a4))
* complete Phase 3 - Read-only MVP ([25b0fd4](https://github.com/thedavidweng/monarchmoney-cli/commit/25b0fd4522b97e9b4d137fed062f1f978b4ef8b5))
* complete Phase 4 - Full Read Coverage ([0607939](https://github.com/thedavidweng/monarchmoney-cli/commit/0607939beb90eaaf329fd132c270f2b6dc1c9a71))
* complete Phase 5 - Safety & Mutations ([64dff5b](https://github.com/thedavidweng/monarchmoney-cli/commit/64dff5b8928b89b93b7b8ae8854df2fcdca9dc2b))
* complete Phase 6 - Distribution (GoReleaser, CI, completions) ([6345d96](https://github.com/thedavidweng/monarchmoney-cli/commit/6345d96c6332fe21e9b030c1cf4d904a019b976c))
* complete Phase 6 - Quality & Polish ([6a5763c](https://github.com/thedavidweng/monarchmoney-cli/commit/6a5763cfc22b071e95df019d09baebd647d8d62a))
* complete Phase 8 - SQLite Cache (sync, search, stats) ([dc2ff61](https://github.com/thedavidweng/monarchmoney-cli/commit/dc2ff6164aedf622fa2fd1a08353950ff684e118))
* complete tag lifecycle (show, update, delete, reorder) ([fd1df9d](https://github.com/thedavidweng/monarchmoney-cli/commit/fd1df9dbbce040caff28bdf2b05700504f779fe1))
* complete tag lifecycle (show, update, delete, reorder) ([118e599](https://github.com/thedavidweng/monarchmoney-cli/commit/118e599c9626eab37c848828c76dc25f18abe954))
* **export:** add opt-in gzip compression ([#118](https://github.com/thedavidweng/monarchmoney-cli/issues/118)) ([88a5196](https://github.com/thedavidweng/monarchmoney-cli/commit/88a519645826c7f66c121a50dfa9ffbe8c71daf8))
* extend cache into full-fidelity archive replica ([14c2288](https://github.com/thedavidweng/monarchmoney-cli/commit/14c228849d9935814fa911494d4d23acb6427694))
* fill budget gaps (settings, groups, create, clear, rollover) ([729e474](https://github.com/thedavidweng/monarchmoney-cli/commit/729e474e7916f3c7191ce62bd251141c5703c47d))
* fill budget gaps (settings, groups, create, clear, rollover) ([e691b26](https://github.com/thedavidweng/monarchmoney-cli/commit/e691b26dbff3dc150b1b98ab1bfd76a93706c739))
* fill categories gaps (show, reactivate, reorder, groups CRUD) ([3916879](https://github.com/thedavidweng/monarchmoney-cli/commit/3916879db97f20d6c7b4a49cfee1792125215601))
* fill categories gaps (show, reactivate, reorder, groups CRUD) ([bf5240a](https://github.com/thedavidweng/monarchmoney-cli/commit/bf5240a1cdf8b382eb8b599b1e7012dee69b959a))
* fill goals gaps (lifecycle, events, contributions, budgets) ([845b4c5](https://github.com/thedavidweng/monarchmoney-cli/commit/845b4c5fd768ae0b8ba52e2467c5e7b6ec751f77))
* fill goals gaps (lifecycle, events, contributions, budgets) ([868ff7f](https://github.com/thedavidweng/monarchmoney-cli/commit/868ff7fba5764b20aa592ce3d38050398526e977))
* fill investments gaps (accounts, holdings, securities, manual CRUD) ([cb51672](https://github.com/thedavidweng/monarchmoney-cli/commit/cb51672eb0ce178b18bc4fcd528c1106627200ab))
* fill investments gaps (accounts, holdings, securities, manual CRUD) ([5bda27f](https://github.com/thedavidweng/monarchmoney-cli/commit/5bda27ff78a90e275609b79049473d6424938783))
* fill recurring gaps (streams, summary, create, remove) ([e8286b4](https://github.com/thedavidweng/monarchmoney-cli/commit/e8286b419b10adbbc4cf2cb5e3aede2dfac4ec14))
* fill recurring gaps (streams, summary, create, remove) ([a78c7ed](https://github.com/thedavidweng/monarchmoney-cli/commit/a78c7edd8150cc833af193b7b986a612af023afa))
* fill transactions gaps (unsplit, attachment show/delete, goal link) ([52c74a8](https://github.com/thedavidweng/monarchmoney-cli/commit/52c74a8bff89ba7324f38ec735bbaa716003fcbd))
* fill transactions gaps (unsplit, attachment show/delete, goal link) ([d7cded6](https://github.com/thedavidweng/monarchmoney-cli/commit/d7cded6df86684688a165178b6821a280864199f))
* full rule and merchant input-surface parity ([66a481b](https://github.com/thedavidweng/monarchmoney-cli/commit/66a481b347fe4dc23c4e9dcc3bec891761b6caf1))
* full rule and merchant input-surface parity ([1bbbea9](https://github.com/thedavidweng/monarchmoney-cli/commit/1bbbea9fed8d32a4a9bec9b1f0dff9f00000f1a1))
* HTTP hardening, mutation no-retry, overview command, VCS build info ([#18](https://github.com/thedavidweng/monarchmoney-cli/issues/18)) ([5b3f6c5](https://github.com/thedavidweng/monarchmoney-cli/commit/5b3f6c56d5800feb99a2d4eaced3891f5dfdc7c1))
* improve hledger generation, cache upgrade and ledger-backup docs ([57ae26b](https://github.com/thedavidweng/monarchmoney-cli/commit/57ae26b64ae7acce3f619e51a89d5d40e6348391))
* manage receipt inbox (list, show, download, match, update, settings) ([f62c9b3](https://github.com/thedavidweng/monarchmoney-cli/commit/f62c9b355a6a6d68948630040eaee62d16f31d14))
* manage receipt inbox (list, show, download, match, update, settings) ([ad7626f](https://github.com/thedavidweng/monarchmoney-cli/commit/ad7626f3c7210567cb028df4d32d27a0b05d9f86))
* one-way regenerating hledger backup (plain-text ledger ownership) ([66654a9](https://github.com/thedavidweng/monarchmoney-cli/commit/66654a9a0703d3c551004f16e6985ec1aa78ba87))
* release v0.3.2 — production hardening ([a15bc52](https://github.com/thedavidweng/monarchmoney-cli/commit/a15bc52255406160569e001974e5383ec3e16285))
* show session path after successful login for transparency ([3a5bb66](https://github.com/thedavidweng/monarchmoney-cli/commit/3a5bb6666891e353dd575c13c6536771c32a0646))
* stdlib config, ORM-free cache, complete handler migration ([399b4fc](https://github.com/thedavidweng/monarchmoney-cli/commit/399b4fc9cc55dec8b29d9054907084fe694dc0cc))
* **tests:** add E2E CLI tests with auto-discovery and coverage ([329d50d](https://github.com/thedavidweng/monarchmoney-cli/commit/329d50d30b1189ce28ff15207412b1e73e903219))
* true-up unreconciled balances via opening entries ([0e14a2b](https://github.com/thedavidweng/monarchmoney-cli/commit/0e14a2b5f88746171066e33160a78220ca039bb0))


### Bug Fixes

* **accounts:** send input objects for account mutations ([#35](https://github.com/thedavidweng/monarchmoney-cli/issues/35)) ([911096b](https://github.com/thedavidweng/monarchmoney-cli/commit/911096b3af5fc09a2d719761f0c0927cec7d77a2))
* **accounts:** tolerate list or object payload errors ([#53](https://github.com/thedavidweng/monarchmoney-cli/issues/53)) ([18e86b8](https://github.com/thedavidweng/monarchmoney-cli/commit/18e86b812d97da1e45f6ab4995e89180a8353032))
* add force_push and fetch-depth: 0 ([dd5ba3f](https://github.com/thedavidweng/monarchmoney-cli/commit/dd5ba3f352cd99908be6d48b846ec3f8b26682c4))
* add force_push and fetch-depth: 0 ([130b465](https://github.com/thedavidweng/monarchmoney-cli/commit/130b465db908e4cadeea14266452ea03af982dbb))
* add skip-github-release to prevent duplicate release creation ([f74ac1f](https://github.com/thedavidweng/monarchmoney-cli/commit/f74ac1f7c2592eded4e15c927d34f03271e0f1ae))
* add spacing between banner and version text ([15fe441](https://github.com/thedavidweng/monarchmoney-cli/commit/15fe4411c806021ed7aa7ff7d341ec0b636dd20f))
* add workflow permissions, fix session path injection, show help after banner ([6a353ce](https://github.com/thedavidweng/monarchmoney-cli/commit/6a353ce145841105858b3928950e02ac06c576bc))
* address CI lint failure and review feedback ([6cbfb3f](https://github.com/thedavidweng/monarchmoney-cli/commit/6cbfb3fcaa94710210b88b9fda09b2376907cf0a))
* address Copilot review suggestions ([2d36adc](https://github.com/thedavidweng/monarchmoney-cli/commit/2d36adcb5263b0313b41c91d1bddd672f1bca847))
* address Go production review findings ([c24158b](https://github.com/thedavidweng/monarchmoney-cli/commit/c24158b37a72039c426ad1fb103e6e02760a50c4))
* address Greptile review comments ([5652aa2](https://github.com/thedavidweng/monarchmoney-cli/commit/5652aa2cdf63604008dbf261411214dc623a153b))
* address PR review — Windows path safety, perm test, doctor coverage ([c2065e5](https://github.com/thedavidweng/monarchmoney-cli/commit/c2065e5f0b28798dc18b6a6d929f7d1740f1bddb))
* address review comments ([ff841de](https://github.com/thedavidweng/monarchmoney-cli/commit/ff841debde85a14cd5ef7e92e454f3416cadf137))
* address review findings and raise receipt coverage ([ed48dae](https://github.com/thedavidweng/monarchmoney-cli/commit/ed48dae3c1d8a570d1e13389af428971476c530e))
* address review findings and Windows CI failure ([036ac17](https://github.com/thedavidweng/monarchmoney-cli/commit/036ac1777e70f637287886fc37204442707d65b5))
* address review findings and Windows CI failure ([f24b16b](https://github.com/thedavidweng/monarchmoney-cli/commit/f24b16b3ae54e4ac36d55d3bf6c83c97d6e8ebdb))
* apply release-please workflow fixes and goreleaser mode change ([f36bafa](https://github.com/thedavidweng/monarchmoney-cli/commit/f36bafa490be3601cad2030d2d791860468ef151))
* bypass target_commitish by using gh release create ([531a8d9](https://github.com/thedavidweng/monarchmoney-cli/commit/531a8d9c80fc444ed668be210b17bb865cf98edd))
* **ci:** protect live drift reports ([#101](https://github.com/thedavidweng/monarchmoney-cli/issues/101)) ([92bfbed](https://github.com/thedavidweng/monarchmoney-cli/commit/92bfbed5e52acc6252513d257251c5e405b14048))
* **ci:** select the exact source-built linter binary ([#91](https://github.com/thedavidweng/monarchmoney-cli/issues/91)) ([5000efb](https://github.com/thedavidweng/monarchmoney-cli/commit/5000efb55ae6385d310703974233d9c895d4a826))
* **ci:** verify Codecov uploader before execution ([#100](https://github.com/thedavidweng/monarchmoney-cli/issues/100)) ([93308d1](https://github.com/thedavidweng/monarchmoney-cli/commit/93308d1f6dd4de8d4e9c12a58ccb017e66aa539f))
* correct mirror action SHA ([052b4f3](https://github.com/thedavidweng/monarchmoney-cli/commit/052b4f3a54496e4c2472ab332b97effcdf93e557))
* correct mirror action SHA ([2ba01f1](https://github.com/thedavidweng/monarchmoney-cli/commit/2ba01f194d98baf3c4a9bac3e28750d31ceea2ae))
* defer CI inputs until template PR merges ([363a30b](https://github.com/thedavidweng/monarchmoney-cli/commit/363a30bb336950caa07a453539bbdfbb820d9236))
* detect release via manifest/tag version mismatch ([d5e984f](https://github.com/thedavidweng/monarchmoney-cli/commit/d5e984f03494865a4c117726ca9a0b19cebe62fa))
* drop fields removed from the Monarch accounts API ([0f386a0](https://github.com/thedavidweng/monarchmoney-cli/commit/0f386a04a9d2230d1ef983bde936ffc8a67dbdbf))
* ensure tag exists before release-please creates release ([7b23295](https://github.com/thedavidweng/monarchmoney-cli/commit/7b2329522bbf0de5eb4f82bc3e61c2ef5d382317))
* fail wait job on timeout instead of proceeding ([e35f036](https://github.com/thedavidweng/monarchmoney-cli/commit/e35f03630646c31be601bcdb625e4a28d4300e93))
* golangci-lint v2 config and macOS symlink test ([52a6a61](https://github.com/thedavidweng/monarchmoney-cli/commit/52a6a618ae26c9ea06a32eac6852c9fc56af067e))
* harden release-please workflow ([833ea13](https://github.com/thedavidweng/monarchmoney-cli/commit/833ea13c8dae3460db246135835b64fa6be9786a))
* **homebrew:** add post-install hook to clear quarantine attrs ([84189fe](https://github.com/thedavidweng/monarchmoney-cli/commit/84189fe21ae7d5b23842b77dc6cfbdf8a65c26e3))
* let release-please create GitHub release, consolidate GoReleaser into same workflow ([8ea5845](https://github.com/thedavidweng/monarchmoney-cli/commit/8ea5845dcb43fba8e42dd0fd4aeb35d2a9471155))
* let release-please create tags and releases ([2044c39](https://github.com/thedavidweng/monarchmoney-cli/commit/2044c39109cea2cab11a59059672695f08d86cbe))
* make gh release create idempotent for retry safety ([5637b52](https://github.com/thedavidweng/monarchmoney-cli/commit/5637b528cebd3e9741cc8ef1601777f5544521fb))
* merge duplicate Web_GetHoldings operation into one query ([e2bb1ee](https://github.com/thedavidweng/monarchmoney-cli/commit/e2bb1eed5ef1bb61d54798024f61b41ec5231422))
* move banner to version command, restore default help behavior ([5bc89e0](https://github.com/thedavidweng/monarchmoney-cli/commit/5bc89e0ae195bb0060fa26c8ca6e8f017cd7af88))
* move codecov ignore to root level ([ff8e781](https://github.com/thedavidweng/monarchmoney-cli/commit/ff8e7818361ab19e6f62b420dab312b7a1a287fd))
* move defaultDirFor to shared paths.go for Windows compilation ([154428a](https://github.com/thedavidweng/monarchmoney-cli/commit/154428a98343fef120179ee39ab018b0fdadaded))
* move installation instructions from goreleaser to release-please workflow ([d1724b2](https://github.com/thedavidweng/monarchmoney-cli/commit/d1724b2e1c9861d28ec805f2a619533b2aa4eb8c))
* parse and display detailed API error messages during login ([38393bd](https://github.com/thedavidweng/monarchmoney-cli/commit/38393bd680b3e2c6246529527cbb2d89b26c685d))
* pin action SHA, remove test.txt, add permissions ([310d5c0](https://github.com/thedavidweng/monarchmoney-cli/commit/310d5c002f955510aaedcf0040a0f50e6911bbc1))
* pin release-please action and make awk resilient ([2971ee9](https://github.com/thedavidweng/monarchmoney-cli/commit/2971ee998a589475b41f4ce43f5f469f899e6407))
* quote on trigger for YAML 1.1 parsers ([8fe8246](https://github.com/thedavidweng/monarchmoney-cli/commit/8fe8246211eaa1849210dd34a9e70629cb1644fc))
* read live token inside shell step, not job if ([d6694bf](https://github.com/thedavidweng/monarchmoney-cli/commit/d6694bf0fcb015769e0b90d0cb60e6568be1447e))
* rebuild caches with partial legacy schemas ([bc3a7a8](https://github.com/thedavidweng/monarchmoney-cli/commit/bc3a7a839a973112ac6522afeec01bf0f5c9f79b))
* **release:** notarize macOS executables and refresh Go tooling ([#89](https://github.com/thedavidweng/monarchmoney-cli/issues/89)) ([8a7457f](https://github.com/thedavidweng/monarchmoney-cli/commit/8a7457f2f7447075b81a7b8f102c928bf5020e93))
* remove --verify-tag from draft release step ([1ca165d](https://github.com/thedavidweng/monarchmoney-cli/commit/1ca165d1f9d3d856c4fbf28d6e1abd867cf6b021))
* remove ./ prefix from go install path ([8d37924](https://github.com/thedavidweng/monarchmoney-cli/commit/8d379242f2342e200df95e20ace6ecc6748bd127))
* remove invalid command input from release-please v4 workflow ([5b43280](https://github.com/thedavidweng/monarchmoney-cli/commit/5b432807503438c50214a6c1ba8ed8122e2f4b13))
* remove invalid generate_completions_from_executable from cask hooks ([47f6e74](https://github.com/thedavidweng/monarchmoney-cli/commit/47f6e741d48a2a9ead791208b2c94e6755e73ede))
* remove leading whitespace from INSTALL heredoc ([cdc4354](https://github.com/thedavidweng/monarchmoney-cli/commit/cdc43548addead7181a28504918576e0ba4b193a))
* repair account migration and attachment uploads ([#127](https://github.com/thedavidweng/monarchmoney-cli/issues/127)) ([f551c3c](https://github.com/thedavidweng/monarchmoney-cli/commit/f551c3c4728535cfac16d126adb341ab2577c06d))
* repair release-please workflow YAML ([3136825](https://github.com/thedavidweng/monarchmoney-cli/commit/3136825d27008bc803dd37db8c237e110bf2addf))
* resolve test report issues - implement attachments list, networth command, remove stubs ([4c982d5](https://github.com/thedavidweng/monarchmoney-cli/commit/4c982d539b2d744d00fc1e9b2893658c4e16ad8c))
* restore release.yml for GoReleaser, set mode: append ([cfb1672](https://github.com/thedavidweng/monarchmoney-cli/commit/cfb16725a362b1aa2b6d4a7429896b5788d9da75))
* restore release.yml for tag-triggered GoReleaser, simplify release-please workflow ([c09c8b7](https://github.com/thedavidweng/monarchmoney-cli/commit/c09c8b703e4ef79f61662e63b642d1d269f069bc))
* revert to combined-step release workflow ([de91cdd](https://github.com/thedavidweng/monarchmoney-cli/commit/de91cdd6cce930b08aff7c5370268598b9e6b620))
* set include-component-in-tag to false for plain v* tags ([da1c05a](https://github.com/thedavidweng/monarchmoney-cli/commit/da1c05a189786d3e2bffb4b20b7461f560eb69b1))
* surface ledger backup regeneration failure as sync warning ([6e162bf](https://github.com/thedavidweng/monarchmoney-cli/commit/6e162bf20c62ba0ad39d6100c6b92a510055eb2c))
* switch back to brews (formula) from homebrew_casks ([ddc8ec7](https://github.com/thedavidweng/monarchmoney-cli/commit/ddc8ec7cf0b4fb3c9f200c9b86c0c4d37899d98d))
* **tags:** drop unused includeTransactionCount variable ([#51](https://github.com/thedavidweng/monarchmoney-cli/issues/51)) ([8cf215b](https://github.com/thedavidweng/monarchmoney-cli/commit/8cf215b0cc74d0d343a70fca9bdaf5632d28eb4f))
* **test:** make TestAnalyzeBurnRateJSON date-independent ([bed90f5](https://github.com/thedavidweng/monarchmoney-cli/commit/bed90f5c6257ae0b8484a5308616bc6b0656cb9f))
* unescape backticks in INSTALL heredoc ([097a2e7](https://github.com/thedavidweng/monarchmoney-cli/commit/097a2e72dbbfee6ed36a6abc09a68df970f4d5f8))
* update cosign signing to v3 bundle format ([bdeca97](https://github.com/thedavidweng/monarchmoney-cli/commit/bdeca979a699e0d3d7fa17032f552146f5946d06))
* update goreleaser homebrew config ([9c649cb](https://github.com/thedavidweng/monarchmoney-cli/commit/9c649cb4f09c296ce68a9b07c2039e1a0f3b3ea1))
* upload Go and CLI coverage ([#97](https://github.com/thedavidweng/monarchmoney-cli/issues/97)) ([8e33986](https://github.com/thedavidweng/monarchmoney-cli/commit/8e33986dcdbbd9dc56380bebf8b4de47109dc7c0))
* use double quotes for INSTALL variable to expand TAG ([6ee79ce](https://github.com/thedavidweng/monarchmoney-cli/commit/6ee79ced9f68ed7e84c117bb90800f7338ac1e1e))
* use draft release to avoid GoReleaser race condition ([4fb22ea](https://github.com/thedavidweng/monarchmoney-cli/commit/4fb22ea142d8b70be2436fbe6bd9dd0b1713280e))
* use heredoc for INSTALL to avoid shell interpretation ([104bc0b](https://github.com/thedavidweng/monarchmoney-cli/commit/104bc0b79af8a633b7696a4653282caf7cd8a844))
* use manual release detection pattern to eliminate race condition ([0ebf564](https://github.com/thedavidweng/monarchmoney-cli/commit/0ebf5640b55349b04a5ab9d0ea46246cb4f886b7))
* use mode: append for GoReleaser resilience ([dcdc4c4](https://github.com/thedavidweng/monarchmoney-cli/commit/dcdc4c4c0973b0025a717a4f421d438d3e2941f0))
* use PAT for release-please (GITHUB_TOKEN blocks target_commitish) ([defa535](https://github.com/thedavidweng/monarchmoney-cli/commit/defa535359890fb7ecdef4452b98bc7d2012d398))
* wait for GitHub Release before running GoReleaser ([2b15f91](https://github.com/thedavidweng/monarchmoney-cli/commit/2b15f91ffc4ebf5d71154d2dd8e3ae1b9c661f51))
* Windows cache tests — Close() for SQLite file locks, skip perm check ([2b81874](https://github.com/thedavidweng/monarchmoney-cli/commit/2b8187464504c24e33d7c8fd967c1305c9ab6ba2))
* Windows SQLite file locks and cross-platform test compatibility ([e59e382](https://github.com/thedavidweng/monarchmoney-cli/commit/e59e382a57a7398a7cb7e12feb6d54529edd20e8))


### Performance

* **cache:** batch multi-row SQLite writes and optimize tag search ([#131](https://github.com/thedavidweng/monarchmoney-cli/issues/131)) ([515d1d9](https://github.com/thedavidweng/monarchmoney-cli/commit/515d1d9cc1a55a74da77a82fa5f190f468fbe1ce))
* **cache:** batch sqlite writes and scope relations ([#123](https://github.com/thedavidweng/monarchmoney-cli/issues/123)) ([fd4a43a](https://github.com/thedavidweng/monarchmoney-cli/commit/fd4a43a7d1cc1419d73a7cd62be2f8afb41385fb))
* **hledger:** decompose journal generation and buffer writes ([#132](https://github.com/thedavidweng/monarchmoney-cli/issues/132)) ([54484f3](https://github.com/thedavidweng/monarchmoney-cli/commit/54484f3a3c921702c11c62804a1d811afc640bf3))
* **hledger:** prepare journals once ([#124](https://github.com/thedavidweng/monarchmoney-cli/issues/124)) ([2ebf152](https://github.com/thedavidweng/monarchmoney-cli/commit/2ebf1529f4f71f0689033cb77212a1d543a50eb9))
* parallelize transaction pagination, sync, and analyze queries ([#122](https://github.com/thedavidweng/monarchmoney-cli/issues/122)) ([d2fb915](https://github.com/thedavidweng/monarchmoney-cli/commit/d2fb915a4c0a2f654b2daa4bddfe98ee1d54c772))


### Refactoring

* **cli:** centralize mutation lifecycle into deps.Mutate() ([856ae28](https://github.com/thedavidweng/monarchmoney-cli/commit/856ae28de39db6d5b96794f7602d69684af6dea9))
* **cli:** extract shared command bootstrap and error handling ([8c8deb4](https://github.com/thedavidweng/monarchmoney-cli/commit/8c8deb4269d746d8fa1df231d994987ba8f9a89a))
* decompose monarch services and speed up CSV export ([#135](https://github.com/thedavidweng/monarchmoney-cli/issues/135)) ([b28f6ba](https://github.com/thedavidweng/monarchmoney-cli/commit/b28f6ba64779846f590da87fd5a97a3e1815d5e6))
* reduce TestStoreRoundTrip cyclomatic complexity for Go Report Card ([fddb3f9](https://github.com/thedavidweng/monarchmoney-cli/commit/fddb3f914b1fd6db67116a5858877141be31f60e))
* remove non-essential explanatory comments ([#19](https://github.com/thedavidweng/monarchmoney-cli/issues/19)) ([7a214f6](https://github.com/thedavidweng/monarchmoney-cli/commit/7a214f640d56b3ba6dfcfbe8f8c52a60cb22c509))
* split transaction CLI commands ([#125](https://github.com/thedavidweng/monarchmoney-cli/issues/125)) ([4169cfd](https://github.com/thedavidweng/monarchmoney-cli/commit/4169cfd56efaae0476c6d4e39fdb7bf05d3efa4c))
* **test:** consolidate shared test helpers into testutil package ([876ce58](https://github.com/thedavidweng/monarchmoney-cli/commit/876ce58c940a35f52c74045674cc5b60ed81ec9e))
* use reusable workflows from cli-workflow-template ([2b8e64c](https://github.com/thedavidweng/monarchmoney-cli/commit/2b8e64ca6e8a8904cdf3510e1a873a4486a112d4))


### Documentation

* add Go Report Card badge ([5e04872](https://github.com/thedavidweng/monarchmoney-cli/commit/5e048727d27e85cd54adc8624190e8151afe509e))
* add infrastructure links (CI/CD and docs) ([130740f](https://github.com/thedavidweng/monarchmoney-cli/commit/130740f756e9667a21d54f55f47ab7a24e2e8e84))
* add Monarch Money referral link and fix brew install instructions ([632c184](https://github.com/thedavidweng/monarchmoney-cli/commit/632c1846cf1005910fdbf92720b599ad98109512))
* add Related section linking to money app ([dc98c9e](https://github.com/thedavidweng/monarchmoney-cli/commit/dc98c9e1e521a8eff9d1995700c5c1a9b794c15a))
* add root-level docs for site sync (COMMANDS.md, JSON_SCHEMA.md, CONTEXT.md) ([71793da](https://github.com/thedavidweng/monarchmoney-cli/commit/71793da94936900757e7f9a56623e0f8090334f0))
* add user-facing guides per Diataxis (configuration, ledger backup, transactions, monthly review, agent automation) ([4a4b4ad](https://github.com/thedavidweng/monarchmoney-cli/commit/4a4b4ad8c3d6008f32e5441af79d7f618627c386))
* align reference docs with current functionality ([b0bdf52](https://github.com/thedavidweng/monarchmoney-cli/commit/b0bdf527fef0e1c5817c3b1a333840db1972be55))
* complete Phase 0 - Discovery & API Inventory ([6d03d3b](https://github.com/thedavidweng/monarchmoney-cli/commit/6d03d3b4e11983e8ceb2cc6db68172dff2f9e64b))
* fix review findings in guides ([8e67a3f](https://github.com/thedavidweng/monarchmoney-cli/commit/8e67a3fd7f3f5bbd2425f77457d80ea1e176a5f7))
* make CLI help agent-friendly without reading code ([#63](https://github.com/thedavidweng/monarchmoney-cli/issues/63)) ([9cc2ef7](https://github.com/thedavidweng/monarchmoney-cli/commit/9cc2ef704bec3ba8e90844533a1f5676e9cf7c57))
* point README at moved icon and doc locations ([13767b3](https://github.com/thedavidweng/monarchmoney-cli/commit/13767b3c14c2808d7b7d48a9d272e11502fd18a7))
* record hledger backup architecture decisions ([1b2ac49](https://github.com/thedavidweng/monarchmoney-cli/commit/1b2ac49f5dd17968acd5f63e196a6384c66bcf20))
* refactor agent instructions with progressive disclosure ([#79](https://github.com/thedavidweng/monarchmoney-cli/issues/79)) ([3a1d8e0](https://github.com/thedavidweng/monarchmoney-cli/commit/3a1d8e0c0c9e52160dab310a930c1b4db0ed66f2))
* refresh README and fix CI badge ([e3c9814](https://github.com/thedavidweng/monarchmoney-cli/commit/e3c9814d29041c661e11683275506f80fa7c10f6))
* remove duplicate files, inline doc-sync rule ([bd496eb](https://github.com/thedavidweng/monarchmoney-cli/commit/bd496ebec19e4b6642cd36abafeba743fdc87026))
* remove retired Go Report Card badge ([cfdda06](https://github.com/thedavidweng/monarchmoney-cli/commit/cfdda06e30372a120fbc8e60b4f32b8d3e924970))
* remove retired Go Report Card badge ([bffabab](https://github.com/thedavidweng/monarchmoney-cli/commit/bffababbed638489cccb3812a2753c1be8436fde))
* require squash merges to keep release notes clean ([#54](https://github.com/thedavidweng/monarchmoney-cli/issues/54)) ([70e7a6d](https://github.com/thedavidweng/monarchmoney-cli/commit/70e7a6d1f8431c83f10dc056b222062dfcc345f9))
* restructure README to match canvas-cli pattern ([5b8179b](https://github.com/thedavidweng/monarchmoney-cli/commit/5b8179ba87c49e2ec922ce29e3806a7a08e7531e))
* standardize README badges ([76726f7](https://github.com/thedavidweng/monarchmoney-cli/commit/76726f7da041cab814465ffae2a014c51459498f))
* strip r_source param from referral link ([2e96a5e](https://github.com/thedavidweng/monarchmoney-cli/commit/2e96a5eac83b4e2fa54c6d0a4ea812d67fa0aeaa))
* sync completion command and CLI changes with docs ([72fa6c0](https://github.com/thedavidweng/monarchmoney-cli/commit/72fa6c041e6d958d55e4378027bb6c80f0edae40))
* user-facing guides per Diátaxis (fixes [#28](https://github.com/thedavidweng/monarchmoney-cli/issues/28)) ([3306556](https://github.com/thedavidweng/monarchmoney-cli/commit/3306556b15d30f87f06c646c81440a00e19e4aff))

## [0.13.2](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.13.1...v0.13.2) (2026-12-20)


### Performance

* **cache:** batch multi-row SQLite writes and optimize tag search ([#131](https://github.com/thedavidweng/monarchmoney-cli/issues/131)) ([515d1d9](https://github.com/thedavidweng/monarchmoney-cli/commit/515d1d9cc1a55a74da77a82fa5f190f468fbe1ce))
* **hledger:** decompose journal generation and buffer writes ([#132](https://github.com/thedavidweng/monarchmoney-cli/issues/132)) ([54484f3](https://github.com/thedavidweng/monarchmoney-cli/commit/54484f3a3c921702c11c62804a1d811afc640bf3))


### Refactoring

* decompose monarch services and speed up CSV export ([#135](https://github.com/thedavidweng/monarchmoney-cli/issues/135)) ([b28f6ba](https://github.com/thedavidweng/monarchmoney-cli/commit/b28f6ba64779846f590da87fd5a97a3e1815d5e6))

## [0.13.1](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.13.0...v0.13.1) (2026-12-11)


### Bug Fixes

* repair account migration and attachment uploads ([#127](https://github.com/thedavidweng/monarchmoney-cli/issues/127)) ([f551c3c](https://github.com/thedavidweng/monarchmoney-cli/commit/f551c3c4728535cfac16d126adb341ab2577c06d))


### Performance

* **cache:** batch sqlite writes and scope relations ([#123](https://github.com/thedavidweng/monarchmoney-cli/issues/123)) ([fd4a43a](https://github.com/thedavidweng/monarchmoney-cli/commit/fd4a43a7d1cc1419d73a7cd62be2f8afb41385fb))
* **hledger:** prepare journals once ([#124](https://github.com/thedavidweng/monarchmoney-cli/issues/124)) ([2ebf152](https://github.com/thedavidweng/monarchmoney-cli/commit/2ebf1529f4f71f0689033cb77212a1d543a50eb9))
* parallelize transaction pagination, sync, and analyze queries ([#122](https://github.com/thedavidweng/monarchmoney-cli/issues/122)) ([d2fb915](https://github.com/thedavidweng/monarchmoney-cli/commit/d2fb915a4c0a2f654b2daa4bddfe98ee1d54c772))


### Refactoring

* split transaction CLI commands ([#125](https://github.com/thedavidweng/monarchmoney-cli/issues/125)) ([4169cfd](https://github.com/thedavidweng/monarchmoney-cli/commit/4169cfd56efaae0476c6d4e39fdb7bf05d3efa4c))

## [0.13.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.12.4...v0.13.0) (2026-12-06)


### Features

* **export:** add opt-in gzip compression ([#118](https://github.com/thedavidweng/monarchmoney-cli/issues/118)) ([88a5196](https://github.com/thedavidweng/monarchmoney-cli/commit/88a519645826c7f66c121a50dfa9ffbe8c71daf8))

## [0.12.4](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.12.3...v0.12.4) (2026-12-04)


### Bug Fixes

* **ci:** protect live drift reports ([#101](https://github.com/thedavidweng/monarchmoney-cli/issues/101)) ([92bfbed](https://github.com/thedavidweng/monarchmoney-cli/commit/92bfbed5e52acc6252513d257251c5e405b14048))
* **ci:** verify Codecov uploader before execution ([#100](https://github.com/thedavidweng/monarchmoney-cli/issues/100)) ([93308d1](https://github.com/thedavidweng/monarchmoney-cli/commit/93308d1f6dd4de8d4e9c12a58ccb017e66aa539f))
* upload Go and CLI coverage ([#97](https://github.com/thedavidweng/monarchmoney-cli/issues/97)) ([8e33986](https://github.com/thedavidweng/monarchmoney-cli/commit/8e33986dcdbbd9dc56380bebf8b4de47109dc7c0))

## [0.12.3](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.12.2...v0.12.3) (2026-10-26)


### Bug Fixes

* **ci:** select the exact source-built linter binary ([#91](https://github.com/thedavidweng/monarchmoney-cli/issues/91)) ([5000efb](https://github.com/thedavidweng/monarchmoney-cli/commit/5000efb55ae6385d310703974233d9c895d4a826))

## [0.12.2](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.12.1...v0.12.2) (2026-10-26)


### Bug Fixes

* **release:** notarize macOS executables and refresh Go tooling ([#89](https://github.com/thedavidweng/monarchmoney-cli/issues/89)) ([8a7457f](https://github.com/thedavidweng/monarchmoney-cli/commit/8a7457f2f7447075b81a7b8f102c928bf5020e93))

## [0.12.1](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.12.0...v0.12.1) (2026-10-15)


### Documentation

* refactor agent instructions with progressive disclosure ([#79](https://github.com/thedavidweng/monarchmoney-cli/issues/79)) ([3a1d8e0](https://github.com/thedavidweng/monarchmoney-cli/commit/3a1d8e0c0c9e52160dab310a930c1b4db0ed66f2))

## [0.12.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.11.0...v0.12.0) (2026-10-09)


### Features

* full rule and merchant input-surface parity ([66a481b](https://github.com/thedavidweng/monarchmoney-cli/commit/66a481b347fe4dc23c4e9dcc3bec891761b6caf1))
* full rule and merchant input-surface parity ([1bbbea9](https://github.com/thedavidweng/monarchmoney-cli/commit/1bbbea9fed8d32a4a9bec9b1f0dff9f00000f1a1))

## [0.11.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.10.1...v0.11.0) (2026-09-22)


### Features

* close mcp-server parity gaps (debt, rule reorder, sync health, whoami, stream review, goal contributions) ([#60](https://github.com/thedavidweng/monarchmoney-cli/issues/60)) ([5f1ab1b](https://github.com/thedavidweng/monarchmoney-cli/commit/5f1ab1b7a9acaca72e969c7bfebe8396aa67dc74))


### Documentation

* make CLI help agent-friendly without reading code ([#63](https://github.com/thedavidweng/monarchmoney-cli/issues/63)) ([9cc2ef7](https://github.com/thedavidweng/monarchmoney-cli/commit/9cc2ef704bec3ba8e90844533a1f5676e9cf7c57))

## [0.10.1](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.10.0...v0.10.1) (2026-09-21)


### Documentation

* require squash merges to keep release notes clean ([#54](https://github.com/thedavidweng/monarchmoney-cli/issues/54)) ([70e7a6d](https://github.com/thedavidweng/monarchmoney-cli/commit/70e7a6d1f8431c83f10dc056b222062dfcc345f9))

## [0.10.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.9.0...v0.10.0) (2026-09-20)


### Features

* add household domain (profile, members, preferences) ([9fad448](https://github.com/thedavidweng/monarchmoney-cli/commit/9fad448ec074553e6a941bf192a9f1e75bb09142))
* add merchants domain (list, show, rename, delete) ([f27b8d7](https://github.com/thedavidweng/monarchmoney-cli/commit/f27b8d790249e16ae7e1f2fbef8772ce94b4aec8))
* add reports domain (report data, saved reports) ([a12e713](https://github.com/thedavidweng/monarchmoney-cli/commit/a12e7130594a4098be31a67c2e136669e54ff3cb))
* complete tag lifecycle (show, update, delete, reorder) ([fd1df9d](https://github.com/thedavidweng/monarchmoney-cli/commit/fd1df9dbbce040caff28bdf2b05700504f779fe1))
* fill budget gaps (settings, groups, create, clear, rollover) ([729e474](https://github.com/thedavidweng/monarchmoney-cli/commit/729e474e7916f3c7191ce62bd251141c5703c47d))
* fill categories gaps (show, reactivate, reorder, groups CRUD) ([3916879](https://github.com/thedavidweng/monarchmoney-cli/commit/3916879db97f20d6c7b4a49cfee1792125215601))
* fill goals gaps (lifecycle, events, contributions, budgets) ([845b4c5](https://github.com/thedavidweng/monarchmoney-cli/commit/845b4c5fd768ae0b8ba52e2467c5e7b6ec751f77))
* fill investments gaps (accounts, holdings, securities, manual CRUD) ([cb51672](https://github.com/thedavidweng/monarchmoney-cli/commit/cb51672eb0ce178b18bc4fcd528c1106627200ab))
* fill recurring gaps (streams, summary, create, remove) ([e8286b4](https://github.com/thedavidweng/monarchmoney-cli/commit/e8286b419b10adbbc4cf2cb5e3aede2dfac4ec14))
* fill transactions gaps (unsplit, attachment show/delete, goal link) ([52c74a8](https://github.com/thedavidweng/monarchmoney-cli/commit/52c74a8bff89ba7324f38ec735bbaa716003fcbd))
* improve hledger generation, cache upgrade and ledger-backup docs ([57ae26b](https://github.com/thedavidweng/monarchmoney-cli/commit/57ae26b64ae7acce3f619e51a89d5d40e6348391))
* manage receipt inbox (list, show, download, match, update, settings) ([f62c9b3](https://github.com/thedavidweng/monarchmoney-cli/commit/f62c9b355a6a6d68948630040eaee62d16f31d14))


### Bug Fixes

* **accounts:** send input objects for account mutations ([#35](https://github.com/thedavidweng/monarchmoney-cli/issues/35)) ([911096b](https://github.com/thedavidweng/monarchmoney-cli/commit/911096b3af5fc09a2d719761f0c0927cec7d77a2))
* **accounts:** tolerate list or object payload errors ([#53](https://github.com/thedavidweng/monarchmoney-cli/issues/53)) ([18e86b8](https://github.com/thedavidweng/monarchmoney-cli/commit/18e86b812d97da1e45f6ab4995e89180a8353032))
* address review findings and raise receipt coverage ([ed48dae](https://github.com/thedavidweng/monarchmoney-cli/commit/ed48dae3c1d8a570d1e13389af428971476c530e))
* merge duplicate Web_GetHoldings operation into one query ([e2bb1ee](https://github.com/thedavidweng/monarchmoney-cli/commit/e2bb1eed5ef1bb61d54798024f61b41ec5231422))
* quote on trigger for YAML 1.1 parsers ([8fe8246](https://github.com/thedavidweng/monarchmoney-cli/commit/8fe8246211eaa1849210dd34a9e70629cb1644fc))
* read live token inside shell step, not job if ([d6694bf](https://github.com/thedavidweng/monarchmoney-cli/commit/d6694bf0fcb015769e0b90d0cb60e6568be1447e))
* **tags:** drop unused includeTransactionCount variable ([#51](https://github.com/thedavidweng/monarchmoney-cli/issues/51)) ([8cf215b](https://github.com/thedavidweng/monarchmoney-cli/commit/8cf215b0cc74d0d343a70fca9bdaf5632d28eb4f))


### Documentation

* remove retired Go Report Card badge ([cfdda06](https://github.com/thedavidweng/monarchmoney-cli/commit/cfdda06e30372a120fbc8e60b4f32b8d3e924970))

## [0.9.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.8.0...v0.9.0) (2026-08-21)


### Features

* add monarch hledger backup for regenerating plain-text ledger ([51d418d](https://github.com/thedavidweng/monarchmoney-cli/commit/51d418d6d4172e0998b042262e355e4d106557ef))
* add upload endpoints and live endpoint verification ([8562288](https://github.com/thedavidweng/monarchmoney-cli/commit/8562288e14c5e91f648ef4157be8d2cc3d689ba5))
* extend cache into full-fidelity archive replica ([14c2288](https://github.com/thedavidweng/monarchmoney-cli/commit/14c228849d9935814fa911494d4d23acb6427694))
* one-way regenerating hledger backup (plain-text ledger ownership) ([66654a9](https://github.com/thedavidweng/monarchmoney-cli/commit/66654a9a0703d3c551004f16e6985ec1aa78ba87))
* true-up unreconciled balances via opening entries ([0e14a2b](https://github.com/thedavidweng/monarchmoney-cli/commit/0e14a2b5f88746171066e33160a78220ca039bb0))


### Bug Fixes

* address review findings and Windows CI failure ([036ac17](https://github.com/thedavidweng/monarchmoney-cli/commit/036ac1777e70f637287886fc37204442707d65b5))
* address review findings and Windows CI failure ([f24b16b](https://github.com/thedavidweng/monarchmoney-cli/commit/f24b16b3ae54e4ac36d55d3bf6c83c97d6e8ebdb))
* drop fields removed from the Monarch accounts API ([0f386a0](https://github.com/thedavidweng/monarchmoney-cli/commit/0f386a04a9d2230d1ef983bde936ffc8a67dbdbf))
* rebuild caches with partial legacy schemas ([bc3a7a8](https://github.com/thedavidweng/monarchmoney-cli/commit/bc3a7a839a973112ac6522afeec01bf0f5c9f79b))
* surface ledger backup regeneration failure as sync warning ([6e162bf](https://github.com/thedavidweng/monarchmoney-cli/commit/6e162bf20c62ba0ad39d6100c6b92a510055eb2c))


### Documentation

* add user-facing guides per Diataxis (configuration, ledger backup, transactions, monthly review, agent automation) ([4a4b4ad](https://github.com/thedavidweng/monarchmoney-cli/commit/4a4b4ad8c3d6008f32e5441af79d7f618627c386))
* align reference docs with current functionality ([b0bdf52](https://github.com/thedavidweng/monarchmoney-cli/commit/b0bdf527fef0e1c5817c3b1a333840db1972be55))
* fix review findings in guides ([8e67a3f](https://github.com/thedavidweng/monarchmoney-cli/commit/8e67a3fd7f3f5bbd2425f77457d80ea1e176a5f7))
* record hledger backup architecture decisions ([1b2ac49](https://github.com/thedavidweng/monarchmoney-cli/commit/1b2ac49f5dd17968acd5f63e196a6384c66bcf20))
* user-facing guides per Diátaxis (fixes [#28](https://github.com/thedavidweng/monarchmoney-cli/issues/28)) ([3306556](https://github.com/thedavidweng/monarchmoney-cli/commit/3306556b15d30f87f06c646c81440a00e19e4aff))

## [0.8.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.7.0...v0.8.0) (2026-08-15)


### Features

* align GraphQL operation names with official Monarch API and add missing endpoints ([31fa52b](https://github.com/thedavidweng/monarchmoney-cli/commit/31fa52b23a767d88e1a5c2c78ffd091258e24e7b))

## [0.7.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.6.0...v0.7.0) (2026-07-28)


### Features

* HTTP hardening, mutation no-retry, overview command, VCS build info ([#18](https://github.com/thedavidweng/monarchmoney-cli/issues/18)) ([5b3f6c5](https://github.com/thedavidweng/monarchmoney-cli/commit/5b3f6c56d5800feb99a2d4eaced3891f5dfdc7c1))


### Bug Fixes

* let release-please create tags and releases ([2044c39](https://github.com/thedavidweng/monarchmoney-cli/commit/2044c39109cea2cab11a59059672695f08d86cbe))


### Refactoring

* remove non-essential explanatory comments ([#19](https://github.com/thedavidweng/monarchmoney-cli/issues/19)) ([7a214f6](https://github.com/thedavidweng/monarchmoney-cli/commit/7a214f640d56b3ba6dfcfbe8f8c52a60cb22c509))

## [0.6.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.5.0...v0.6.0) (2026-07-25)


### Features

* align with CLI fleet standard ([55ce9fd](https://github.com/thedavidweng/monarchmoney-cli/commit/55ce9fdf3c0f6b7fc055c1b910b56bee9b0e4905))
* stdlib config, ORM-free cache, complete handler migration ([399b4fc](https://github.com/thedavidweng/monarchmoney-cli/commit/399b4fc9cc55dec8b29d9054907084fe694dc0cc))


### Bug Fixes

* add force_push and fetch-depth: 0 ([dd5ba3f](https://github.com/thedavidweng/monarchmoney-cli/commit/dd5ba3f352cd99908be6d48b846ec3f8b26682c4))
* add force_push and fetch-depth: 0 ([130b465](https://github.com/thedavidweng/monarchmoney-cli/commit/130b465db908e4cadeea14266452ea03af982dbb))
* apply release-please workflow fixes and goreleaser mode change ([f36bafa](https://github.com/thedavidweng/monarchmoney-cli/commit/f36bafa490be3601cad2030d2d791860468ef151))
* correct mirror action SHA ([052b4f3](https://github.com/thedavidweng/monarchmoney-cli/commit/052b4f3a54496e4c2472ab332b97effcdf93e557))
* correct mirror action SHA ([2ba01f1](https://github.com/thedavidweng/monarchmoney-cli/commit/2ba01f194d98baf3c4a9bac3e28750d31ceea2ae))
* fail wait job on timeout instead of proceeding ([e35f036](https://github.com/thedavidweng/monarchmoney-cli/commit/e35f03630646c31be601bcdb625e4a28d4300e93))
* harden release-please workflow ([833ea13](https://github.com/thedavidweng/monarchmoney-cli/commit/833ea13c8dae3460db246135835b64fa6be9786a))
* make gh release create idempotent for retry safety ([5637b52](https://github.com/thedavidweng/monarchmoney-cli/commit/5637b528cebd3e9741cc8ef1601777f5544521fb))
* move installation instructions from goreleaser to release-please workflow ([d1724b2](https://github.com/thedavidweng/monarchmoney-cli/commit/d1724b2e1c9861d28ec805f2a619533b2aa4eb8c))
* pin action SHA, remove test.txt, add permissions ([310d5c0](https://github.com/thedavidweng/monarchmoney-cli/commit/310d5c002f955510aaedcf0040a0f50e6911bbc1))
* pin release-please action and make awk resilient ([2971ee9](https://github.com/thedavidweng/monarchmoney-cli/commit/2971ee998a589475b41f4ce43f5f469f899e6407))
* remove --verify-tag from draft release step ([1ca165d](https://github.com/thedavidweng/monarchmoney-cli/commit/1ca165d1f9d3d856c4fbf28d6e1abd867cf6b021))
* remove ./ prefix from go install path ([8d37924](https://github.com/thedavidweng/monarchmoney-cli/commit/8d379242f2342e200df95e20ace6ecc6748bd127))
* remove invalid generate_completions_from_executable from cask hooks ([47f6e74](https://github.com/thedavidweng/monarchmoney-cli/commit/47f6e741d48a2a9ead791208b2c94e6755e73ede))
* remove leading whitespace from INSTALL heredoc ([cdc4354](https://github.com/thedavidweng/monarchmoney-cli/commit/cdc43548addead7181a28504918576e0ba4b193a))
* repair release-please workflow YAML ([3136825](https://github.com/thedavidweng/monarchmoney-cli/commit/3136825d27008bc803dd37db8c237e110bf2addf))
* revert to combined-step release workflow ([de91cdd](https://github.com/thedavidweng/monarchmoney-cli/commit/de91cdd6cce930b08aff7c5370268598b9e6b620))
* unescape backticks in INSTALL heredoc ([097a2e7](https://github.com/thedavidweng/monarchmoney-cli/commit/097a2e72dbbfee6ed36a6abc09a68df970f4d5f8))
* use double quotes for INSTALL variable to expand TAG ([6ee79ce](https://github.com/thedavidweng/monarchmoney-cli/commit/6ee79ced9f68ed7e84c117bb90800f7338ac1e1e))
* use draft release to avoid GoReleaser race condition ([4fb22ea](https://github.com/thedavidweng/monarchmoney-cli/commit/4fb22ea142d8b70be2436fbe6bd9dd0b1713280e))
* use heredoc for INSTALL to avoid shell interpretation ([104bc0b](https://github.com/thedavidweng/monarchmoney-cli/commit/104bc0b79af8a633b7696a4653282caf7cd8a844))
* use manual release detection pattern to eliminate race condition ([0ebf564](https://github.com/thedavidweng/monarchmoney-cli/commit/0ebf5640b55349b04a5ab9d0ea46246cb4f886b7))
* use mode: append for GoReleaser resilience ([dcdc4c4](https://github.com/thedavidweng/monarchmoney-cli/commit/dcdc4c4c0973b0025a717a4f421d438d3e2941f0))
* wait for GitHub Release before running GoReleaser ([2b15f91](https://github.com/thedavidweng/monarchmoney-cli/commit/2b15f91ffc4ebf5d71154d2dd8e3ae1b9c661f51))


### Documentation

* point README at moved icon and doc locations ([13767b3](https://github.com/thedavidweng/monarchmoney-cli/commit/13767b3c14c2808d7b7d48a9d272e11502fd18a7))

## [0.5.0](https://github.com/thedavidweng/monarchmoney-cli/compare/v0.4.0...v0.5.0) (2026-06-18)


### Features

* add shell completion generation to Homebrew cask ([fba91e0](https://github.com/thedavidweng/monarchmoney-cli/commit/fba91e0fccae01c427e2d8f7d3fb2b433f52ff44))


### Bug Fixes

* address CI lint failure and review feedback ([6cbfb3f](https://github.com/thedavidweng/monarchmoney-cli/commit/6cbfb3fcaa94710210b88b9fda09b2376907cf0a))
* address Go production review findings ([c24158b](https://github.com/thedavidweng/monarchmoney-cli/commit/c24158b37a72039c426ad1fb103e6e02760a50c4))
* address review comments ([ff841de](https://github.com/thedavidweng/monarchmoney-cli/commit/ff841debde85a14cd5ef7e92e454f3416cadf137))
* defer CI inputs until template PR merges ([363a30b](https://github.com/thedavidweng/monarchmoney-cli/commit/363a30bb336950caa07a453539bbdfbb820d9236))
* golangci-lint v2 config and macOS symlink test ([52a6a61](https://github.com/thedavidweng/monarchmoney-cli/commit/52a6a618ae26c9ea06a32eac6852c9fc56af067e))
* move codecov ignore to root level ([ff8e781](https://github.com/thedavidweng/monarchmoney-cli/commit/ff8e7818361ab19e6f62b420dab312b7a1a287fd))
* set include-component-in-tag to false for plain v* tags ([da1c05a](https://github.com/thedavidweng/monarchmoney-cli/commit/da1c05a189786d3e2bffb4b20b7461f560eb69b1))


### Refactoring

* reduce TestStoreRoundTrip cyclomatic complexity for Go Report Card ([fddb3f9](https://github.com/thedavidweng/monarchmoney-cli/commit/fddb3f914b1fd6db67116a5858877141be31f60e))
* use reusable workflows from cli-workflow-template ([2b8e64c](https://github.com/thedavidweng/monarchmoney-cli/commit/2b8e64ca6e8a8904cdf3510e1a873a4486a112d4))


### Documentation

* add Go Report Card badge ([5e04872](https://github.com/thedavidweng/monarchmoney-cli/commit/5e048727d27e85cd54adc8624190e8151afe509e))
* add infrastructure links (CI/CD and docs) ([130740f](https://github.com/thedavidweng/monarchmoney-cli/commit/130740f756e9667a21d54f55f47ab7a24e2e8e84))
* add root-level docs for site sync (COMMANDS.md, JSON_SCHEMA.md, CONTEXT.md) ([71793da](https://github.com/thedavidweng/monarchmoney-cli/commit/71793da94936900757e7f9a56623e0f8090334f0))
* refresh README and fix CI badge ([e3c9814](https://github.com/thedavidweng/monarchmoney-cli/commit/e3c9814d29041c661e11683275506f80fa7c10f6))
* remove duplicate files, inline doc-sync rule ([bd496eb](https://github.com/thedavidweng/monarchmoney-cli/commit/bd496ebec19e4b6642cd36abafeba743fdc87026))
* restructure README to match canvas-cli pattern ([5b8179b](https://github.com/thedavidweng/monarchmoney-cli/commit/5b8179ba87c49e2ec922ce29e3806a7a08e7531e))
* standardize README badges ([76726f7](https://github.com/thedavidweng/monarchmoney-cli/commit/76726f7da041cab814465ffae2a014c51459498f))

## [0.4.0] - 2026-06-12


### ✨ New Features

- Add Cobra shell completion, command groups, examples, flag completions
- Add Windows platform support
- Add XDG_STATE_HOME support on Linux with legacy fallback

### 🐛 Bug Fixes

- Address Greptile review comments
- Update cosign signing to v3 bundle format
- Address Copilot review suggestions
- Address PR review — Windows path safety, perm test, doctor coverage
- Move defaultDirFor to shared paths.go for Windows compilation
- Windows cache tests — Close() for SQLite file locks, skip perm check
- Windows SQLite file locks and cross-platform test compatibility

### 📝 Documentation

- Sync completion command and CLI changes with docs

### 📦 Dependencies

- Maximize GoReleaser capabilities
- Add golangci-lint configuration

### 🔧 Chores

- Bump version to v0.4.0
## [0.3.2] - 2026-06-03


### ♻️ Refactoring

- **cli**: Extract shared command bootstrap and error handling
- **cli**: Centralize mutation lifecycle into deps.Mutate()
- **test**: Consolidate shared test helpers into testutil package

### ✨ New Features

- Release v0.3.2 — production hardening

### 🐛 Bug Fixes

- **test**: Make TestAnalyzeBurnRateJSON date-independent

### 🔧 Chores

- Set up agent skills configuration
- Minimize AGENTS.md with progressive disclosure
- Relicense to Apache License 2.0

### 🧪 Tests

- **cli**: Add coverage for accounts, transactions, budgets, and cashflow commands
- **cli**: Add transactions.show and categories.list coverage
## [0.3.1] - 2026-05-18


### ✨ New Features

- Add monarch butterfly ASCII art to startup
- **tests**: Add E2E CLI tests with auto-discovery and coverage

### 🐛 Bug Fixes

- Add workflow permissions, fix session path injection, show help after banner
- Move banner to version command, restore default help behavior
- Add spacing between banner and version text
- **homebrew**: Add post-install hook to clear quarantine attrs

### 📝 Documentation

- Add Related section linking to money app
## [0.3.0] - 2026-05-10


### ✨ New Features

- Add goals, investments, trends, balance-at, and enrich existing queries

### 📝 Documentation

- Add Monarch Money referral link and fix brew install instructions
- Strip r_source param from referral link

### 🔧 Chores

- Bump version to v0.3.0
## [0.2.2] - 2026-05-09


### 🔧 Chores

- Bump version to v0.2.2
## [0.2.1] - 2026-05-09


### 🐛 Bug Fixes

- Switch back to brews (formula) from homebrew_casks
## [0.2.0] - 2026-05-09


### 🔧 Chores

- Bump version to v0.2.0
## [0.1.4] - 2026-05-09


### ✨ New Features

- Add transaction rules, splits, bulk-categorize, advanced filters, and spending summary

### 🐛 Bug Fixes

- Resolve test report issues - implement attachments list, networth command, remove stubs
## [0.1.2] - 2026-05-09


### ✨ New Features

- Show session path after successful login for transparency

### 🐛 Bug Fixes

- Parse and display detailed API error messages during login
- Update goreleaser homebrew config

### 🔧 Chores

- Fix goreleaser v2 deprecations
- Bump version to 0.1.2-dev
- Release 0.1.2
## [0.1.1] - 2026-05-09


### ✨ New Features

- Add interactive MFA support and env var bindings for login

### 📦 Dependencies

- Upgrade GitHub Actions to node24
## [0.1.0] - 2026-05-09


### ✨ New Features

- Complete Phase 1 - Project Foundation
- Complete Phase 2 - Auth & GraphQL Client
- Complete Phase 3 - Read-only MVP
- Complete Phase 4 - Full Read Coverage
- Complete Phase 5 - Safety & Mutations
- Complete Phase 6 - Quality & Polish
- Complete missing Phase 4 read capabilities (institutions, attachments, search)
- Complete missing Phase 5 mutations (manual accounts, history upload, tx create/split, budget reset)
- Complete Phase 6 - Distribution (GoReleaser, CI, completions)
- Complete Phase 8 - SQLite Cache (sync, search, stats)
- Complete Phase 10 - Hardening & v1.0 (docs, tests, tree freeze)
- Complete go rewrite of monarchmoney-cli with full capability coverage and security features

### 📝 Documentation

- Complete Phase 0 - Discovery & API Inventory

### 📦 Dependencies

- Automate release to homebrew-tap and add go install documentation

### 🔧 Chores

- Apply audit fixes and prepare for history cleanup
- Cleanup .gitignore after history purge
- Release v0.1.0

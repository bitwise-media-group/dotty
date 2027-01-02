# Changelog

## [0.6.2](https://github.com/bitwise-media-group/dotty/compare/v0.6.1...v0.6.2) (2027-01-02)


### Bug Fixes

* **deps:** update module charm.land/bubbletea/v2 to v2.4.2 ([#305](https://github.com/bitwise-media-group/dotty/issues/305)) ([0a48f50](https://github.com/bitwise-media-group/dotty/commit/0a48f50d22fcf720d4481bb32aa30be635c3ee4d))
* **deps:** update module charm.land/lipgloss/v2 to v2.1.2 ([#306](https://github.com/bitwise-media-group/dotty/issues/306)) ([fa75374](https://github.com/bitwise-media-group/dotty/commit/fa75374faf6d5062492ebbd682483cd212d6fd51))
* **deps:** update module github.com/charmbracelet/x/ansi to v0.12.3 ([#304](https://github.com/bitwise-media-group/dotty/issues/304)) ([2afc4c9](https://github.com/bitwise-media-group/dotty/commit/2afc4c9596ceb4731eaf5a20a60b9cfe31650a6f))
* **git:** read auto-merge settings through the GraphQL API ([db305c5](https://github.com/bitwise-media-group/dotty/commit/db305c574cc5f8645f2ee4ecb84ab1f86170a0c5))

## [0.6.1](https://github.com/bitwise-media-group/dotty/compare/v0.6.0...v0.6.1) (2026-12-30)


### Features

* **git:** clean up squash-merged branches ([41d1a5c](https://github.com/bitwise-media-group/dotty/commit/41d1a5ce341af906d4f3b85644ce4c1b5327a294))
* **git:** squash layers locally when proposing ([2d3c461](https://github.com/bitwise-media-group/dotty/commit/2d3c4619d0aedcd227de3f50ed01b1b96240cf7f))
* **git:** summarise all commits in a pull request description ([8784629](https://github.com/bitwise-media-group/dotty/commit/87846292966cdb6f881312f280f164b295490d4d))


### Bug Fixes

* **deps:** update bitwise-media-group/github-workflows action to v9 ([#296](https://github.com/bitwise-media-group/dotty/issues/296)) ([c1f7877](https://github.com/bitwise-media-group/dotty/commit/c1f78778a6d9141eab7552f56b83d89c6f3a316d))
* **deps:** update module charm.land/bubbletea/v2 to v2.4.0 ([#293](https://github.com/bitwise-media-group/dotty/issues/293)) ([46cd66f](https://github.com/bitwise-media-group/dotty/commit/46cd66f1749349ef05ba6d16da94dbf966e4d9a6))
* **deps:** update module charm.land/bubbletea/v2 to v2.4.1 ([#295](https://github.com/bitwise-media-group/dotty/issues/295)) ([9c4d38e](https://github.com/bitwise-media-group/dotty/commit/9c4d38e804a1c3c6696ef3eebbbda2c792c971d1))
* **deps:** update module github.com/charmbracelet/x/ansi to v0.12.1 ([#292](https://github.com/bitwise-media-group/dotty/issues/292)) ([5c484a3](https://github.com/bitwise-media-group/dotty/commit/5c484a3fe2725aba98823f79d1787610e9987ee6))
* **deps:** update module github.com/charmbracelet/x/ansi to v0.12.2 ([#299](https://github.com/bitwise-media-group/dotty/issues/299)) ([847a535](https://github.com/bitwise-media-group/dotty/commit/847a5350bb97407ba44099085d96d330e86852c4))
* **git:** clear stack lineage of branches that no longer exist ([7ffc842](https://github.com/bitwise-media-group/dotty/commit/7ffc842ba218d6b26439e41ad18f55ad6e0c326f))

## [0.6.0](https://github.com/bitwise-media-group/dotty/compare/v0.5.2...v0.6.0) (2026-12-15)


### ⚠ BREAKING CHANGES

* **scaffold:** rex-app@snapshot conflicts with rex-app. Machines with the stable cask must run `brew uninstall --cask rex-app` before the next bootstrap, since dotty doesn't uninstall packages.

### Features

* **rex:** add rex setup for terminfo and the cyberdream themes ([4a2b188](https://github.com/bitwise-media-group/dotty/commit/4a2b188d3ff832f8b1d204cad6d0f96feae0977b))
* **rex:** report codex status through rex program status ([5f0691c](https://github.com/bitwise-media-group/dotty/commit/5f0691cc022a365d31411ef0e3f025665045b852))
* **scaffold:** add terminal selection with rex ([31a6003](https://github.com/bitwise-media-group/dotty/commit/31a6003e3a86b547aa7e1465089a4cb35849c206))
* **scaffold:** install rex from the snapshot cask ([5392fb6](https://github.com/bitwise-media-group/dotty/commit/5392fb6e156608730c04a68c3e5dd46dda1c63dd))
* **scaffold:** tmux-style rex resize repeat, tab digits and tab labels ([cd311b0](https://github.com/bitwise-media-group/dotty/commit/cd311b0e2a708f5e1acf665374cc411cd73f9def))
* **session:** add backend-neutral session new ([9106fbb](https://github.com/bitwise-media-group/dotty/commit/9106fbb6063806fdc14f22fde682d33b27b15bc7))


### Bug Fixes

* **deps:** update bitwise-media-group/github-workflows action to v8.5.0 ([#269](https://github.com/bitwise-media-group/dotty/issues/269)) ([ee39a58](https://github.com/bitwise-media-group/dotty/commit/ee39a58c061e03130f7129a8aef9e3a001c2e975))
* **deps:** update bitwise-media-group/github-workflows action to v8.5.1 ([#279](https://github.com/bitwise-media-group/dotty/issues/279)) ([d3f4a60](https://github.com/bitwise-media-group/dotty/commit/d3f4a6040778d5e22f672793d633f9a2c6ba34d4))
* **deps:** update module charm.land/bubbles/v2 to v2.2.2 ([#267](https://github.com/bitwise-media-group/dotty/issues/267)) ([343dde0](https://github.com/bitwise-media-group/dotty/commit/343dde0af69ed1f4bf7ebfe79c9af966752836b3))
* **deps:** update module charm.land/bubbletea/v2 to v2.1.2 ([#264](https://github.com/bitwise-media-group/dotty/issues/264)) ([a68ec88](https://github.com/bitwise-media-group/dotty/commit/a68ec8876b9eefa01fff472d3007544710087674))
* **deps:** update module charm.land/bubbletea/v2 to v2.1.3 ([#271](https://github.com/bitwise-media-group/dotty/issues/271)) ([a3cbb21](https://github.com/bitwise-media-group/dotty/commit/a3cbb21dc3a21c55190b7cea2f8dad0f367d7a9f))
* **deps:** update module charm.land/bubbletea/v2 to v2.2.0 ([#275](https://github.com/bitwise-media-group/dotty/issues/275)) ([6d4c219](https://github.com/bitwise-media-group/dotty/commit/6d4c219f81279813d9084637260ddd4a8cf4c99d))
* **deps:** update module charm.land/bubbletea/v2 to v2.3.0 ([#281](https://github.com/bitwise-media-group/dotty/issues/281)) ([b1ea03c](https://github.com/bitwise-media-group/dotty/commit/b1ea03c2a4b7e1a8b39d5dda84ee22e3fc39c140))
* **deps:** update module github.com/charmbracelet/x/ansi to v0.11.10 ([#266](https://github.com/bitwise-media-group/dotty/issues/266)) ([2d42ea1](https://github.com/bitwise-media-group/dotty/commit/2d42ea119662dbfb1066be8f360d6fd145c47b3b))
* **deps:** update module golang.org/x/term to v0.49.0 ([#282](https://github.com/bitwise-media-group/dotty/issues/282)) ([9eb156c](https://github.com/bitwise-media-group/dotty/commit/9eb156ca60425041e603375b2394d70c1ef099cb))
* **linker:** drop mise dotfile entries whose source moved ([fd0a6e2](https://github.com/bitwise-media-group/dotty/commit/fd0a6e29b1256565a02b729de38c21139ab9ac8e))
* **rex:** reach the app's server and get rex terminfo setup working ([f321ba5](https://github.com/bitwise-media-group/dotty/commit/f321ba5ea5bc18949951edf65ebc97a438976a51))
* **scaffold:** enable the ghostty nvim plugin only when Ghostty is installed ([8949edb](https://github.com/bitwise-media-group/dotty/commit/8949edb5c15be0d474d102f816d3b3da5321f9c1))
* **scaffold:** launch grok with --trust and focus new agent tabs in rex ([0d9ad63](https://github.com/bitwise-media-group/dotty/commit/0d9ad6376b1ed913da2457ab37220c7bf3abf41f))

## [0.5.2](https://github.com/bitwise-media-group/dotty/compare/v0.5.1...v0.5.2) (2026-11-20)


### Features

* **agents:** add Pi as a coding-agent harness ([8fbb7ed](https://github.com/bitwise-media-group/dotty/commit/8fbb7ed96993b56c1a5371c09a6d54a5dbc2399b))
* **agents:** allow cgr.dev and mise-versions.jdx.dev through the sandbox ([1490e29](https://github.com/bitwise-media-group/dotty/commit/1490e29f0c2af293aa8d8e0f3af3128398f35812))
* **agents:** default Claude Code to Opus with per-model high effort ([4f16d72](https://github.com/bitwise-media-group/dotty/commit/4f16d72ccf0a41322156280dfbd8d35de447f5c3))


### Bug Fixes

* **deps:** update bitwise-media-group/github-workflows action to v8.4.0 ([#256](https://github.com/bitwise-media-group/dotty/issues/256)) ([3df1f83](https://github.com/bitwise-media-group/dotty/commit/3df1f83d83327de2b7ee8726d3ee11026502a00f))
* **deps:** update module charm.land/lipgloss/v2 to v2.1.1 ([#259](https://github.com/bitwise-media-group/dotty/issues/259)) ([f9be7a9](https://github.com/bitwise-media-group/dotty/commit/f9be7a959d78d96e3a1cca2b1f91439e24a9a1b7))
* **deps:** update module golang.org/x/crypto to v0.59.0 ([177f847](https://github.com/bitwise-media-group/dotty/commit/177f8473fb7984c939ddb38e9ccec51864b69546))
* **tmux:** report extended keys in csi-u format ([cdd9e0e](https://github.com/bitwise-media-group/dotty/commit/cdd9e0e2a9b4ef2f04b9e83c6a612ec4e92d76fd))

## [0.5.1](https://github.com/bitwise-media-group/dotty/compare/v0.5.0...v0.5.1) (2026-11-15)


### Bug Fixes

* **deps:** update module charm.land/lipgloss/v2 to v2.1.0 ([#252](https://github.com/bitwise-media-group/dotty/issues/252)) ([400f9d7](https://github.com/bitwise-media-group/dotty/commit/400f9d720ce42f59c27b69957cff04da9f2fe261))
* **deps:** update module golang.org/x/term to v0.48.0 ([#253](https://github.com/bitwise-media-group/dotty/issues/253)) ([d248d4c](https://github.com/bitwise-media-group/dotty/commit/d248d4cced2a3816b10487383eace8c5098aaaad))

## [0.5.0](https://github.com/bitwise-media-group/dotty/compare/v0.4.0...v0.5.0) (2026-11-12)


### ⚠ BREAKING CHANGES

* **init:** the default agent worktree location moves from <repo>/.worktrees to ~/.local/share/dotty/worktrees. Pass --worktrees .worktrees to keep the old layout.
* **git:** dotty worktree start/end are now dotty git worktree start/remove. Re-run dotty init to re-render the agent hooks.

### Features

* **git:** add user-owned profile.gitconfig for per-profile overrides ([e2fcf47](https://github.com/bitwise-media-group/dotty/commit/e2fcf47f940dad982fff57f22e040ac3390c7754))
* **git:** move worktree under git, add remove ([e084ac1](https://github.com/bitwise-media-group/dotty/commit/e084ac18dfccf1e7f1aab9d41428f36cccb4b76a))
* **git:** remove merged worktrees in git done ([ff1909c](https://github.com/bitwise-media-group/dotty/commit/ff1909c0e1dcf2b55a0185e14ea5cff6245b025d))
* **git:** rename worktree start to add ([5c706da](https://github.com/bitwise-media-group/dotty/commit/5c706daaa90915d66db9ffa1963c8c0d2ae5caee))
* **init:** default agent worktrees outside the repository ([7c0cc99](https://github.com/bitwise-media-group/dotty/commit/7c0cc99aecd17b23d7de3e4e717ef5fa2bb0522c))
* **tmux:** add following session sidebar with agent status ([541fb7a](https://github.com/bitwise-media-group/dotty/commit/541fb7a80e85554552cf2333210c4a0071cf75d5))


### Bug Fixes

* **deps:** bump go to 1.27.4 ([9aa1cb3](https://github.com/bitwise-media-group/dotty/commit/9aa1cb39845a2e9657cc759086b1b057bf2fba8a))
* **deps:** update bitwise-media-group/github-workflows action to v8.3.0 ([#240](https://github.com/bitwise-media-group/dotty/issues/240)) ([2117d7f](https://github.com/bitwise-media-group/dotty/commit/2117d7fb711e41e2e1128184b59363a34161a69f))
* **scaffold:** update Claude settings for recent Claude Code changes ([3c12f17](https://github.com/bitwise-media-group/dotty/commit/3c12f179aa0b050b17db570505c6f7b2ff75fcae))


### Performance Improvements

* **tmux:** only signal agent status on change ([49f04f4](https://github.com/bitwise-media-group/dotty/commit/49f04f4276eb2dc51611e0786a96b9a08ef928ee))

## [0.4.0](https://github.com/bitwise-media-group/dotty/compare/v0.3.4...v0.4.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* dotty init no longer takes --wallpaper or sets the desktop wallpaper; dotty dotfiles status prints mise dot status instead of the ok/missing/stale/conflict report; and the k9s add-on is now named kubernetes.
* **env:** the dotty env add, get, list, remove, run, and use verbs are removed; use fnox set, get, list, remove, exec, and export --all -o .env (namespaces are fnox profiles, -P <ns>). Run dotty env migrate once to move existing keychain credentials and .env.dotty templates into fnox. The global gitignore no longer whitelists .env.dotty and now ignores fnox.local.toml; age moves from the security-keys package set into core.
* **packages:** dotty brewfile and its verbs are gone in favour of dotty packages; init's --dump-brews is now --import-packages (stored answers under the old key still load); the profile Brewfile is no longer read and is converted into profiles/<name>/mise/config.toml on the next init.
* **toolchain:** rename make submodule to toolchain and pin to v3 pre-release

### Features

* **env:** migrate .env.dotty literals into mise.toml [env] ([0c8766d](https://github.com/bitwise-media-group/dotty/commit/0c8766db36e2530da0140ff666c96f799721ee79))
* **env:** replace dotty env with fnox ([bb77111](https://github.com/bitwise-media-group/dotty/commit/bb771114b9d0018e7d6d56e2b2282b03f3815115))
* **fonts:** install lobe-icons into the XDG font dir on linux ([b29d60b](https://github.com/bitwise-media-group/dotty/commit/b29d60b3d8baf5d5e497583b50f7dc0d2357e17f))
* **git:** disable skip cherry pick warning ([9896ae0](https://github.com/bitwise-media-group/dotty/commit/9896ae0de33af0cd469c01071233ef406a345ced))
* **init:** add openclaude as an optional coding agent ([9ab1732](https://github.com/bitwise-media-group/dotty/commit/9ab1732c85df4ea3f21b7dfd643c6433497ebc64))
* **init:** pick the platforms mise.lock covers ([37d2e6c](https://github.com/bitwise-media-group/dotty/commit/37d2e6ccfcbdb3f42c7477cea62993c970f1e02f))
* manage dotfiles, installs and macOS defaults through mise ([de9a947](https://github.com/bitwise-media-group/dotty/commit/de9a94778c3d3b90a279cce684bbbf92289309a4))
* **packages:** replace Homebrew Brewfiles with mise-managed packages ([c0c50a1](https://github.com/bitwise-media-group/dotty/commit/c0c50a1713b599ecb8c927178d2311a457b3ec49))
* **tui:** support locked multi-select options ([3ceb30e](https://github.com/bitwise-media-group/dotty/commit/3ceb30e123c763e15a75c069cb6f7b09c75b9e28))


### Bug Fixes

* **codex:** load dotty settings through the system config layer ([16fead6](https://github.com/bitwise-media-group/dotty/commit/16fead6606bf6e35422a16087b6637107053bbd0))
* **deps:** update bitwise-media-group/github-workflows action to v7.0.1 ([#210](https://github.com/bitwise-media-group/dotty/issues/210)) ([9cb4216](https://github.com/bitwise-media-group/dotty/commit/9cb4216030e2c39b9aba9e862ca348533b7be45c))
* **deps:** update bitwise-media-group/github-workflows action to v8 ([#212](https://github.com/bitwise-media-group/dotty/issues/212)) ([06d6c07](https://github.com/bitwise-media-group/dotty/commit/06d6c075b95faeafb84d6437cab322eb35c41f9c))
* **deps:** update bitwise-media-group/github-workflows action to v8.0.1 ([#219](https://github.com/bitwise-media-group/dotty/issues/219)) ([da18e3e](https://github.com/bitwise-media-group/dotty/commit/da18e3e9ac96fb0a04081fb9bcc2125e3be62743))
* **deps:** update bitwise-media-group/github-workflows action to v8.1.0 ([#230](https://github.com/bitwise-media-group/dotty/issues/230)) ([8f1d9d6](https://github.com/bitwise-media-group/dotty/commit/8f1d9d6e1a64f5e895eddbb4a8f27c208817f04b))
* **deps:** update bitwise-media-group/github-workflows action to v8.1.1 ([#231](https://github.com/bitwise-media-group/dotty/issues/231)) ([896ca01](https://github.com/bitwise-media-group/dotty/commit/896ca01e27e551f9d696984a804f3d81b9736ffe))
* **deps:** update go to 1.27.2 ([0eb40ba](https://github.com/bitwise-media-group/dotty/commit/0eb40ba0abefb65713043cd7470e658f813a3cca))
* **deps:** update go to 1.27.3 ([ca9c762](https://github.com/bitwise-media-group/dotty/commit/ca9c7620e01a2464764daf6577eafe7f0ad15de4))
* **deps:** update module charm.land/bubbletea/v2 to v2.0.10 ([#191](https://github.com/bitwise-media-group/dotty/issues/191)) ([78148d9](https://github.com/bitwise-media-group/dotty/commit/78148d9d1ac3a66328e56330e0f02b7c4f9c889d))
* **deps:** update module charm.land/bubbletea/v2 to v2.1.0 ([#215](https://github.com/bitwise-media-group/dotty/issues/215)) ([c7b34ce](https://github.com/bitwise-media-group/dotty/commit/c7b34ce3e4ca68735dc0308f4c044e0e50c91f16))
* **deps:** update module charm.land/bubbletea/v2 to v2.1.1 ([#229](https://github.com/bitwise-media-group/dotty/issues/229)) ([215e09e](https://github.com/bitwise-media-group/dotty/commit/215e09ee23b6d0274f007c066095623ca9f1a365))
* **deps:** update module github.com/protonmail/go-crypto to v1.5.0 ([#188](https://github.com/bitwise-media-group/dotty/issues/188)) ([c3eccbb](https://github.com/bitwise-media-group/dotty/commit/c3eccbb3e804b8a1851ad25fef979ac515f0b87a))
* **deps:** update module github.com/protonmail/go-crypto to v1.5.1 ([#190](https://github.com/bitwise-media-group/dotty/issues/190)) ([b45fa9f](https://github.com/bitwise-media-group/dotty/commit/b45fa9f4dfcbdd75f755a7dfb847fff1ac2e0f47))
* **deps:** update module github.com/protonmail/go-crypto to v1.5.2 ([#196](https://github.com/bitwise-media-group/dotty/issues/196)) ([751ed20](https://github.com/bitwise-media-group/dotty/commit/751ed206a742e56b51d9a18e600a631504579036))
* **deps:** update module github.com/spf13/pflag to v1.1.0 ([#236](https://github.com/bitwise-media-group/dotty/issues/236)) ([09a62c9](https://github.com/bitwise-media-group/dotty/commit/09a62c9e8503f771b0b5481fbb4fbaa955d0dfd3))
* **deps:** update module golang.org/x/term to v0.46.0 ([#159](https://github.com/bitwise-media-group/dotty/issues/159)) ([c7e7bed](https://github.com/bitwise-media-group/dotty/commit/c7e7bed440bced9242a2bcbc5c4fb52f3d92259c))
* **deps:** update module golang.org/x/term to v0.47.0 ([#216](https://github.com/bitwise-media-group/dotty/issues/216)) ([fcc7d09](https://github.com/bitwise-media-group/dotty/commit/fcc7d09fbc30f34987bc9b069a0dafd7d588886b))
* **mise:** spell out the grok http tool declaration ([2cc61f7](https://github.com/bitwise-media-group/dotty/commit/2cc61f7514301b37c611d8ad81cb4ed6dfc31688))
* **release:** cosign the darwin binaries after notarization ([080329f](https://github.com/bitwise-media-group/dotty/commit/080329fafad14711b161f92f8c1d7883dd7d4728))
* **release:** notarize darwin arches concurrently and wait the full 20m ([3d485ba](https://github.com/bitwise-media-group/dotty/commit/3d485badfdecb70c2273edd0a747b5fd5d58fc6e))
* **release:** pass mise trust through to the goreleaser sbom commands ([43b7138](https://github.com/bitwise-media-group/dotty/commit/43b71382487c5dae4e9bd7ab00f85a526abd9380))
* **scaffold:** replace removed codex approval_policy "untrusted" ([d7b36c4](https://github.com/bitwise-media-group/dotty/commit/d7b36c44bfdd0145eda6856c51e898be718a3b44))


### Build System

* **toolchain:** rename make submodule to toolchain and pin to v3 pre-release ([86d4942](https://github.com/bitwise-media-group/dotty/commit/86d4942751d4e04375d8b142fb4679a186aecb5b))

## [0.3.4](https://github.com/bitwise-media-group/dotty/compare/v0.3.3...v0.3.4) (2026-09-07)


### Features

* **private:** adopt the enclosing repo and seed drop-in dirs on init ([066c99a](https://github.com/bitwise-media-group/dotty/commit/066c99a9eedd34aa8ccd256782f7cbbb45e20edc))
* **release:** sign and notarize macOS binaries ([787add2](https://github.com/bitwise-media-group/dotty/commit/787add2d7630b917ed4aaeee49608924947cba22))


### Bug Fixes

* **deps:** update bitwise-media-group/github-workflows action to v6.3.0 ([#147](https://github.com/bitwise-media-group/dotty/issues/147)) ([9445e0e](https://github.com/bitwise-media-group/dotty/commit/9445e0e07dea284e02ac2a6234503467334372d9))
* **deps:** update module charm.land/bubbles/v2 to v2.2.1 ([#138](https://github.com/bitwise-media-group/dotty/issues/138)) ([b67f619](https://github.com/bitwise-media-group/dotty/commit/b67f619b954c20d58b1748e37664d07744da67ff))

## [0.3.3](https://github.com/bitwise-media-group/dotty/compare/v0.3.2...v0.3.3) (2026-08-24)


### Bug Fixes

* **deps:** update bitwise-media-group/github-workflows action to v6.1.1 ([#122](https://github.com/bitwise-media-group/dotty/issues/122)) ([a7c5123](https://github.com/bitwise-media-group/dotty/commit/a7c5123e7caceeb4562ea562442a5bf7051ebc11))
* **deps:** update bitwise-media-group/github-workflows action to v6.2.0 ([#128](https://github.com/bitwise-media-group/dotty/issues/128)) ([880ad91](https://github.com/bitwise-media-group/dotty/commit/880ad91eaee881e772a4e5c0978265249d4de27f))
* **deps:** update module charm.land/bubbles/v2 to v2.2.0 ([#136](https://github.com/bitwise-media-group/dotty/issues/136)) ([0b8ecdc](https://github.com/bitwise-media-group/dotty/commit/0b8ecdc00430ca1094fdefa17501be0c3c1cad7c))
* **deps:** update module charm.land/bubbletea/v2 to v2.0.9 ([#134](https://github.com/bitwise-media-group/dotty/issues/134)) ([dc04a38](https://github.com/bitwise-media-group/dotty/commit/dc04a38362edf02eac8e96cece88c3a672a7f8b4))
* **deps:** update module charm.land/lipgloss/v2 to v2.0.6 ([#126](https://github.com/bitwise-media-group/dotty/issues/126)) ([ab9983c](https://github.com/bitwise-media-group/dotty/commit/ab9983cd2cbfcaf229e9f59f013962acb65a569f))

## [0.3.2](https://github.com/bitwise-media-group/dotty/compare/v0.3.1...v0.3.2) (2026-08-14)


### Bug Fixes

* **init:** merge into an existing profile Brewfile instead of overwriting ([ce0a229](https://github.com/bitwise-media-group/dotty/commit/ce0a229f0c0b0ae447d3c4f56d748a66e1fa9c9e)), closes [#109](https://github.com/bitwise-media-group/dotty/issues/109)
* **linker:** remove entry symlinks before mirroring copy-deployed files ([a4a4f01](https://github.com/bitwise-media-group/dotty/commit/a4a4f015be348cebeae8bd6d02329c2129695c7f))

## [0.3.1](https://github.com/bitwise-media-group/dotty/compare/v0.3.0...v0.3.1) (2026-08-12)


### Features

* **brewfile:** add remove command with trust revocation ([7fcd9b3](https://github.com/bitwise-media-group/dotty/commit/7fcd9b37d7a75e4d8a7ab80a11158b16fa46e8d5))
* **codex:** render config as a profile layer so codex owns config.toml ([b717722](https://github.com/bitwise-media-group/dotty/commit/b7177229726fa1e2fef99b99d817af6d7e9cd182))
* **linker:** deploy grok hooks as real file copies, not symlinks ([0998766](https://github.com/bitwise-media-group/dotty/commit/099876625999ff0dc32da315eda8cedcebc2e8f0))
* **private:** encrypted per-profile private dotfiles (dotty private) ([056797d](https://github.com/bitwise-media-group/dotty/commit/056797dad8396009c48a5aed60cb75e658582866))
* **scaffold:** allow ~/.local/state in agent sandbox configs ([a59b2dc](https://github.com/bitwise-media-group/dotty/commit/a59b2dc0ab1278bdc1909e7e3d22d768c5713538))


### Bug Fixes

* **brewfile:** run brew bundle install with the terminal attached ([443cf40](https://github.com/bitwise-media-group/dotty/commit/443cf40df8021c67fec84c76f84b908315d0adab))

## [0.3.0](https://github.com/bitwise-media-group/dotty/compare/v0.2.6...v0.3.0) (2026-07-28)


### ⚠ BREAKING CHANGES

* **profile:** `dotty profile new` no longer creates a bare profile directory; it runs the full init flow and always activates the result, so --activate is deprecated and does nothing.

### Features

* **git:** drop landed layers before proposing, add propose --draft ([3341663](https://github.com/bitwise-media-group/dotty/commit/3341663df8f2ffaecd549d3920aa28f7be850de3))
* **git:** own the pull request of every branch in a stack ([fa9db18](https://github.com/bitwise-media-group/dotty/commit/fa9db18403fcfc450aed862bf8ad949d05f91862))
* **profile:** add list, get, and delete verbs ([b28ce06](https://github.com/bitwise-media-group/dotty/commit/b28ce0696b4d40e398188ea51d67876948fe8a61)), closes [#58](https://github.com/bitwise-media-group/dotty/issues/58)
* **profile:** make `profile new` a proxy for `dotty init` ([940359f](https://github.com/bitwise-media-group/dotty/commit/940359fc2436c047eaba16d8a2e5e5c14b1f09c6))
* **scaffold:** add keybinds to launch coding agents unsandboxed ([5cf83c4](https://github.com/bitwise-media-group/dotty/commit/5cf83c4e1a4596725e0b3e6745ab229cc4d9a54f))
* **scaffold:** add Swift language support to the Neovim template ([68a2fd5](https://github.com/bitwise-media-group/dotty/commit/68a2fd5e1dd4215d5d5665148b0d56249d03bd50))
* **scaffold:** allow Swift and mise tooling in agent sandboxes ([d9e2099](https://github.com/bitwise-media-group/dotty/commit/d9e20994ccbd4bd0051a7114c8f47236db3f8c74))

## [0.2.6](https://github.com/bitwise-media-group/dotty/compare/v0.2.5...v0.2.6) (2026-07-22)


### Bug Fixes

* **brewfile:** tap missing third-party taps before brew bundle add ([ca843e3](https://github.com/bitwise-media-group/dotty/commit/ca843e3d7fa69932dc363edf12ad1970233e12cc))

## [0.2.5](https://github.com/bitwise-media-group/dotty/compare/v0.2.4...v0.2.5) (2026-07-21)


### Features

* **git:** push new stack branches to origin on start/append ([f2b841b](https://github.com/bitwise-media-group/dotty/commit/f2b841bd61d22d4fe910aba8ad7ce3da2479d6cd))


### Bug Fixes

* **scaffold:** disable EQUALS expansion in the zsh template ([e924bbd](https://github.com/bitwise-media-group/dotty/commit/e924bbd00bb558f908a7efbc250f39949e5d15c7))

## [0.2.4](https://github.com/bitwise-media-group/dotty/compare/v0.2.3...v0.2.4) (2026-07-20)


### Features

* **git:** add --auto-merge flag to propose ([b906b14](https://github.com/bitwise-media-group/dotty/commit/b906b1412949fb0ece3a196228b7c929fbef84a4))
* **git:** add --browse and --copy flags to propose ([4172f60](https://github.com/bitwise-media-group/dotty/commit/4172f6071195acdedcc47348147853c0324a84c9))
* **git:** read flag defaults from git configuration ([c9a64e5](https://github.com/bitwise-media-group/dotty/commit/c9a64e5cf531dd09ede3ccc3c39299a47657ed77))
* **linker:** retire legacy files that shadow the rendered config ([4bf4b6a](https://github.com/bitwise-media-group/dotty/commit/4bf4b6afbae4c75f9a39b978ab35fbe651e89db0))
* **scaffold:** trust the bitwise-media-group tap in core.Brewfile ([669c341](https://github.com/bitwise-media-group/dotty/commit/669c341eec458e58c99f6f2fe9ed254c26b851ed))


### Bug Fixes

* **signing-key:** answer ssh yes/no prompts with CONFIRM, not GETPIN ([4a86b41](https://github.com/bitwise-media-group/dotty/commit/4a86b41634201b14c24b4e13a8e71033d810caef))

## [0.2.3](https://github.com/bitwise-media-group/dotty/compare/v0.2.2...v0.2.3) (2026-07-19)


### Features

* **brewfile:** dedupe adds and record trusted: true on new entries ([a31c87a](https://github.com/bitwise-media-group/dotty/commit/a31c87a05405950ee9e0b61931c4a9dfb2c7e501))
* **git:** push trunk from done and track origin from start ([c4d8f16](https://github.com/bitwise-media-group/dotty/commit/c4d8f16d4601ac285f34b057a67a8e4a62284339))
* **init:** finish the interview before acting, and brew dotty itself ([48ccadd](https://github.com/bitwise-media-group/dotty/commit/48ccadd87b05018f84effaedb130d2060d43869b))

## [0.2.2](https://github.com/bitwise-media-group/dotty/compare/v0.2.1...v0.2.2) (2026-07-18)


### Bug Fixes

* **release:** ship static shell completions in the Homebrew cask ([16cb6e9](https://github.com/bitwise-media-group/dotty/commit/16cb6e9a73d90a96555cccac9e61f3a89b5cc1fd))

## [0.2.1](https://github.com/bitwise-media-group/dotty/compare/v0.2.0...v0.2.1) (2026-07-18)


### Bug Fixes

* **build:** ignore bin so goreleaer does not detect a dirty branch ([2a2e57e](https://github.com/bitwise-media-group/dotty/commit/2a2e57e9ce2ae010a4a132314918cf5022c43391))

## [0.2.0](https://github.com/bitwise-media-group/dotty/compare/v0.1.1...v0.2.0) (2026-07-18)


### ⚠ BREAKING CHANGES

* **git:** dotty git stack now opens the switch picker instead of printing stack status; use dotty git status for the status view.

### Features

* **dotfiles:** add the stow-style linker and dotfiles commands ([073d514](https://github.com/bitwise-media-group/dotty/commit/073d5141a522326b022ed41d330425f99d433c2d))
* **git:** add the signature-preserving stacked branch workflow ([d9447a6](https://github.com/bitwise-media-group/dotty/commit/d9447a63a6ecec85dcfbedbd40fcb5a233032771))
* **git:** rename dotty git stack to dotty git status ([b1b8cc0](https://github.com/bitwise-media-group/dotty/commit/b1b8cc02486d40b6d78504427a7f07f85d54012b))
* **init:** add the dotty init wizard ([377f2c0](https://github.com/bitwise-media-group/dotty/commit/377f2c05b4fd25444e0690e846d1e0580f96cf1f))
* **scaffold:** embed the dotfiles template with repo-shared profiles ([27f6a01](https://github.com/bitwise-media-group/dotty/commit/27f6a0138d4673ff21a68fc14f676ab6c67126e9))
* **security-key:** add a per-profile serial allowlist ([44ca895](https://github.com/bitwise-media-group/dotty/commit/44ca8955ed85a08117378f21b83f76e95847c4b4))
* **signing-key:** route the dotty-ssh-askpass shim to ask-pass ([f9cb2af](https://github.com/bitwise-media-group/dotty/commit/f9cb2afa8e710429e8871f00fcb185111abbeb81))
* **signing-key:** trust enrolled keys in git allowed_signers ([a8eb4b0](https://github.com/bitwise-media-group/dotty/commit/a8eb4b0e4c0471e8698e20f0b0b1765e29e0a508))
* **tmux:** add hidden set-status command for agent lifecycle hooks ([139e70b](https://github.com/bitwise-media-group/dotty/commit/139e70ba38ca7ec16761a6596b448a894537f1ac))
* **tmux:** add tmux new session launcher ([6041bb0](https://github.com/bitwise-media-group/dotty/commit/6041bb04ad13260f071cbdd8d906e135d79dd8a0))
* **tmux:** launch grok in its own agent window ([25ca105](https://github.com/bitwise-media-group/dotty/commit/25ca10561a98ccf807287e4cf967b9e67b6615c1))
* **tui:** add fzf-style fuzzy picker and use it for tmux new ([471f9f1](https://github.com/bitwise-media-group/dotty/commit/471f9f1e13816d8824fd451581fc8baf608fe7d1))
* **tui:** grow the prompt helpers for interview flows ([054eb0c](https://github.com/bitwise-media-group/dotty/commit/054eb0cf14ddb58aa977f7b6c0fe446a0d4a8944))
* **tui:** theme huh/bubbletea prompts with design-system dotty colours ([f6fa25a](https://github.com/bitwise-media-group/dotty/commit/f6fa25a798f2cf30d9f4f6d36687af0841cb9c56)), closes [#13](https://github.com/bitwise-media-group/dotty/issues/13)
* **worktree:** add agent worktree lifecycle commands ([24157bd](https://github.com/bitwise-media-group/dotty/commit/24157bd489aa6aacdb8cce522401a65632ef4cfe))


### Bug Fixes

* **brewfile:** drop obsolete --no-cleanup from brew bundle upgrade ([8376362](https://github.com/bitwise-media-group/dotty/commit/8376362816f8e55ca116a177097d63ebb6c7dbe9)), closes [#27](https://github.com/bitwise-media-group/dotty/issues/27)
* **git:** drop redundant branch names from the PR stack map ([d1dab30](https://github.com/bitwise-media-group/dotty/commit/d1dab30afe40ae55c955affdc8936d27e8ce20f1))
* **git:** populate empty sign-off emails during resign --reset-author ([6004b21](https://github.com/bitwise-media-group/dotty/commit/6004b213314dcdfce0d63b57837ce1f530821485))
* **git:** push only rewritten branches, skip current PR bodies, restore HEAD ([b775164](https://github.com/bitwise-media-group/dotty/commit/b775164b8b9f2a8a509d29124c007d148704f608))
* **release:** finish the make-library migration for SBOM generation ([8ff60c9](https://github.com/bitwise-media-group/dotty/commit/8ff60c94bd2c135bd7a09cefdf772e5c693f6ea0))
* **signing-key:** cache ssh client-auth PINs in the macOS keychain ([c9cf9f5](https://github.com/bitwise-media-group/dotty/commit/c9cf9f5e86c385964e79c8da10e1d7f0dca03c8a))


### Performance Improvements

* **tui:** cap picklist height so long lists render a viewport ([f886dd3](https://github.com/bitwise-media-group/dotty/commit/f886dd3db72192980badc0b3fcdacf53fd55b3cb))

## [0.1.1](https://github.com/bitwise-media-group/dotty/compare/v0.1.0...v0.1.1) (2026-07-01)


### Features

* **signing-key:** add import command for existing key stubs ([2f2ed30](https://github.com/bitwise-media-group/dotty/commit/2f2ed30cca45a00790340164629887e849e4228f))
* **signing-key:** add link verb to select the plugged-in key for ssh ([246421c](https://github.com/bitwise-media-group/dotty/commit/246421cc0ca637e52ae61a1a0454ea63149dff2c))
* **signing-key:** authorize a key on a remote host's authorized_keys ([d917296](https://github.com/bitwise-media-group/dotty/commit/d917296dc2dac0720e7933ec1e833fca560af475))
* **signing-key:** cache the YubiKey PIN in the macOS keychain ([248d1f6](https://github.com/bitwise-media-group/dotty/commit/248d1f6f820f613806c3fdce1b59a9ab7e6e6ce0))


### Bug Fixes

* **docs:** pin man-page .TH date for reproducible generation ([56586a8](https://github.com/bitwise-media-group/dotty/commit/56586a83387f51274a6d8d47ed51fcb6dec22c2c))

## 0.1.0 (2026-06-29)


### ⚠ BREAKING CHANGES

* **env:** a bare `dotty env run -- <command>` no longer exports the whole default namespace; it now requires a .env.dotty (or an explicit --namespace). Pass --namespace=default to restore the previous behavior.

### Features

* **brewfile:** add brew bundle engine with tap-trust flow ([2f5b59b](https://github.com/bitwise-media-group/dotty/commit/2f5b59b37ab300325354322a04eff71832745034))
* **env:** add --in-file to env run for in-memory secret injection ([9bdd53e](https://github.com/bitwise-media-group/dotty/commit/9bdd53e0def08e69c8782dbc5a97f133488c8b35))
* **env:** add keychain-backed credential command ([84159ab](https://github.com/bitwise-media-group/dotty/commit/84159abcc8d876836d7715fec047c556beda9bc8))
* **env:** capture .env files into keychain references ([9dc5e6e](https://github.com/bitwise-media-group/dotty/commit/9dc5e6e82ba42a19cec2e27dd39fb6849fdda8ff))
* **env:** default run and use to .env.dotty in the working directory ([ba9ce96](https://github.com/bitwise-media-group/dotty/commit/ba9ce9687f6cb5c4cfc8603bb663c1c9cd52781d))
* **git:** add `dotty git resign` to rebase and re-sign commits ([0e74e0c](https://github.com/bitwise-media-group/dotty/commit/0e74e0c19d3c32b1a6c0fc46877bd3b65b5f72a7))
* **profile:** add profiles, activation symlink, and brewfile commands ([7348cb6](https://github.com/bitwise-media-group/dotty/commit/7348cb6c0c112aa346feff1b43dbf255522c825d))
* **security-key:** add YubiKey serial aliases with tree multi-select removal ([6e17f27](https://github.com/bitwise-media-group/dotty/commit/6e17f27491424402897d83312b1ea8a39aabd437))
* **signing-key:** add resident SSH signing keys and git commit signing ([28635df](https://github.com/bitwise-media-group/dotty/commit/28635df493509d58c52db6d8f468a0426d9758a0))


### Bug Fixes

* **env:** move serviceName into the darwin keychain backend ([e640fa9](https://github.com/bitwise-media-group/dotty/commit/e640fa9e52ab78153aa21094e417d61f0e121e6a))

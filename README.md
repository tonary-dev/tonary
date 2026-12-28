# Tonary

Tonary is a self-hosted music library, discovery and high-fidelity playback platform for people who maintain their own music collections.

The project is at its foundation stage: the [roadmap](docs/product/roadmap.md) says what is being built now. "Tonary" is a working name. The code is licensed under [Apache-2.0](LICENSE).

- [docs/README.md](docs/README.md) indexes the documentation and explains which documents bind a change.
- [CONTRIBUTING.md](CONTRIBUTING.md) describes the layout, the workflow and how decisions are made.
- [AGENTS.md](AGENTS.md) holds the design rules for coding agents.

```sh
nix develop -c scripts/prepare
nix develop -c scripts/check
```

fetches the dependencies, then runs every verification the repository has.

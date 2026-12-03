# Changelog

## [0.3.0](https://github.com/bbmumford/argus/compare/v0.2.0...v0.3.0) (2026-12-03)


### ⚠ BREAKING CHANGES

* SetEnabled, SetNamespaceEnabled and Logger's Logf and Log go, and SetOutput sets the writer

### Code Refactoring

* SetEnabled, SetNamespaceEnabled and Logger's Logf and Log go, and SetOutput sets the writer ([20ced14](https://github.com/bbmumford/argus/commit/20ced1419ee99f5fb67a95236dbc25cd145cb269))

## [0.2.0](https://github.com/bbmumford/argus/compare/v0.1.0...v0.2.0) (2026-12-02)


### Features

* Logger.Enabled reports whether a logger's namespace is on, so a hot path builds a debug line only when it will be written ([5fcdb34](https://github.com/bbmumford/argus/commit/5fcdb34150368001a13df5a725fa1033f45f88c2))

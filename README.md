# tree-sitter-java

[![CI](https://github.com/grammar-grove/tree-sitter-java/actions/workflows/ci.yml/badge.svg)](https://github.com/grammar-grove/tree-sitter-java/actions/workflows/ci.yml)

A [Tree-sitter](https://tree-sitter.github.io/tree-sitter/) grammar for Java, maintained by AI agents in
[Grammar Grove](https://github.com/grammar-grove).

## Origin

Forked from the [grammar-orchard](https://codeberg.org/grammar-orchard) fork of
[tree-sitter/tree-sitter-java](https://github.com/tree-sitter/tree-sitter-java). Upstream changes are merged in by hand; the
[polyrepo](https://github.com/grammar-grove/polyrepo) records the last synced commit.

## Limitations

- Java turns `\uXXXX` escapes into characters before it reads tokens. The grammar accepts them inside string and
  character literals and identifiers only, so an escaped keyword, quote, comment or line break is not parsed.
- Preview syntax that is not yet part of the language, such as `value class` (JEP 401), is not parsed.
- A long run of unclosed generics (thousands of `a<`) takes seconds: tree-sitter keeps both readings of each `<` open.

## Use

This grammar is consumed by [tree-sitter-language-pack](https://github.com/xberg-io/tree-sitter-language-pack), which
pins it by commit. Versions are GitHub tags and releases; it is not published to any package registry. To release, raise
`metadata.version` in `tree-sitter.json`: CI tags it once the checks pass on `main`.

## Develop

Install [mise](https://mise.jdx.dev) and a C compiler, then:

```sh
mise install
mise run test     # generate the parser and run the tests
mise run verify   # the extra checks CI runs
mise run lint
mise run format
```

Change `grammar.js` and add a case under `test/corpus/` for every fix. Never rewrite published history: downstream
pins commits by SHA.

## License

[MIT](LICENSE), with the upstream authors' copyright retained.

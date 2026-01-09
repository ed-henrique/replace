# Replace

Replaces a text pattern with another. Simply do this:

`replace "pattern1" "pattern2" file`

## Features

By passing a directory, `replace` will automatically tree walk it recursively
to replace in all files contained within.

The `-regex` flag works with [Go Regex Syntax], which includes capturing groups
and variable templates, as [described here][Regexp.Expand].

The `-dry-run` flag shows which files would be affected by executing `replace`.

## Roadmap

- [ ] Write examples for documentation
- [ ] Take `.gitignore` and similar files into account
- [ ] Create `-root-dir` flag to ignore files in subdirectories
- [ ] Create `-ignore` flag to ignore files and directories with a given name
- [ ] Create benchmarks to showcase a comparison with similar tools, such as
`sed`
- [ ] Show a better output for `-dry-run`, possibly with a before-after idea for
the replacements

## Why not simply use `sed`?

Because it's simpler to use and understand, and works recursively with a flag,
instead of piping `find` results into `sed`. It may not be as fast yet, but the
focus is on simplicity.

[Go Regex Syntax]: https://github.com/google/re2/wiki/Syntax
[Regexp.Expand]: https://pkg.go.dev/regexp#Regexp.Expand

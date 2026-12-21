# Renamer

## CLI tool for batch renaming files

## TODO: image preview

## Installation

### Go Install

```bash
go install github.com/heckerman2077/renamer
```

## Build from source

```bash
git clone https://github.com/heckerman2077/renamer
cd renamer
go build
go install
```

The built binary will be installed in `$GOBIN` (check with `go env GOBIN`)

If the `renamer` command is not found, you can either:

* have `$GOBIN` in your `$PATH`
* copy the binary to a directory in your `$PATH`

## Usage

```
Usage: renamer restruct <REGEX> <TEMPLATE> [PATH]
Use regular expression capture groups to capture parts of the original filename,
access the captured groups with curly braces and group number
e.g. {1} is capture group 1

Given files:
01intro.pdf
02basic.pdf
......
19last_topic.pdf
20appendix.pdf

The command below will print a preview of the renames will be printed.
No files will be renamed unless the --confirm flag is given.
I will only show part of the preview here for brevity.

renamer restruct '(\d\d)(.*)(\.pdf)' 'some_title_ch{1}_{2}{3}'


'01basic.pdf' -> 'some_title_ch01_intro.pdf'
'02basic.pdf' -> 'some_title_ch02_basic.pdf'
......
'19last_topic.pdf' -> 'some_title_ch19_last_topic.pdf'
'20appendix.pdf' -> 'some_title_ch20_appendix.pdf'
```

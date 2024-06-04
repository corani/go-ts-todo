# go-ts-todo 

A tool that uses tree-sitter to parse [Go](https://github.com/tree-sitter/tree-sitter-go) source files and 
[comments](https://github.com/stsewd/tree-sitter-comment) within them and returns them in JSON format. 

## Example 

```bash
$ go build . 
$ ./go-ts-todo main.go
```

```json
[
  {
    "tag": "NOTE",
    "user": "daniel",
    "source": "// NOTE(daniel): collect some number of lines of context around the comment,\n// but stay within the parent function / method.",
    "issues": null,
    "context": "func parseGo (ctx context.Context, filepath string, source []byte) ([]Comment, error) {\n    // ...\n\t\t\t\tcase \"source_file\":\n\t\t\t\t\t// NOTE(daniel): the top-level is always a `source_file`.\n\t\t\t\t\tcomment.C
ontext = string(parent.Child(0).Content(source))\n\t\t\t\tdefault:\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\n\t\t\t\tbreak\n\t\t\t}\n\n\t\t\t// NOTE(daniel): collect some number of lines of context around the comment,\n\t\t\t// but stay within 
the parent function / method.\n\t\t\tstart := c.Node.StartPoint()\n\t\t\tstart.Row = max(start.Row-contextLines, parent.StartPoint().Row)\n\n\t\t\tend := c.Node.EndPoint()\n\t\t\tend.Row = min(end.Row+contextLines, parent.EndPoint().Row
)\n\n\t\t\tlines := strings.Split(string(source), \"\\n\")\n\n\n    // ...\n}",
    "file": "main.go",
    "start": {
      "row": 206,
      "column": 3,
      "byte": 4387
    },
    "end": {
      "row": 207,
      "column": 51,
      "byte": 4515
    }
  }
]
```

To run it over all files in a directory, and collect the results in a single array you can use the following command:

```bash
$ rg "// TODO" cmd internal | cut -d: -f1|uniq|xargs -l -iXXX go-ts-todo XXX|jq '.[]|select(.tag=="TODO")' | jq -s '.'
```

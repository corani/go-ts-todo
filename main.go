package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/corani/go-ts-todo/comment"
)

// NOTE: top level comment
const contextLines = 10

type Point struct {
	Row    uint32 `json:"row"`
	Column uint32 `json:"column"`
	Byte   uint32 `json:"byte"`
}

type Comment struct {
	Tag     string   `json:"tag"`
	User    string   `json:"user"`
	Source  string   `json:"source"`
	Issues  []string `json:"issues"`
	Context string   `json:"context"`
	File    string   `json:"file"`
	Start   Point    `json:"start"`
	End     Point    `json:"end"`
}

func parseComment(ctx context.Context, source []byte) (*Comment, error) {
	lang := comment.GetLanguage()

	node, err := sitter.ParseCtx(ctx, source, lang)
	if err != nil {
		return nil, err
	}

	// captures:
	// - 0: tag name
	// - 1: tag user
	// - 2: issue number
	// - 3: source text
	query := `
		(tag (name) @tag ((user)? @user))
		("text" @issue
			(#match? @issue "^#[0-9]+$"))
		((source) @text)
	`

	q, err := sitter.NewQuery([]byte(query), lang)
	if err != nil {
		return nil, err
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(q, node)

	var comment Comment

	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}

		m = qc.FilterPredicates(m, source)

		for _, c := range m.Captures {
			text := c.Node.Content(source)

			switch c.Index {
			case 0:
				comment.Tag = text
			case 1:
				comment.User = text
			case 2:
				comment.Issues = append(comment.Issues, text)
			case 3:
				comment.Source = text
			}
		}
	}

	return &comment, nil
}

func parseGo(ctx context.Context, filepath string, source []byte) ([]Comment, error) {
	lang := golang.GetLanguage()

	node, err := sitter.ParseCtx(ctx, source, lang)
	if err != nil {
		return nil, err
	}

	query := `((comment) @comment)`

	q, err := sitter.NewQuery([]byte(query), lang)
	if err != nil {
		return nil, err
	}

	qc := sitter.NewQueryCursor()
	qc.Exec(q, node)

	var result []Comment

	for {
		m, ok := qc.NextMatch()
		if !ok {
			break
		}

		// TODO(daniel): this is probably not needed, as there are no predicates
		// in the query.
		m = qc.FilterPredicates(m, source)

		for _, c := range m.Captures {
			commentSource := []byte(c.Node.Content(source))

			comment, err := parseComment(ctx, commentSource)
			if err != nil {
				return nil, err
			}

			// NOTE(daniel): we only care about comments that start with a tag. If
			// a comment consist of multiple lines, the subsequent lines will be picked
			// up below.
			if comment.Tag == "" {
				continue
			}

			comment.File = filepath
			comment.Start = Point{
				Row:    c.Node.StartPoint().Row,
				Column: c.Node.StartPoint().Column,
				Byte:   c.Node.StartByte(),
			}
			comment.End = Point{
				Row:    c.Node.EndPoint().Row,
				Column: c.Node.EndPoint().Column,
				Byte:   c.Node.EndByte(),
			}

			// NOTE(daniel): join subsequent comments to the current one, as
			// long as they don't have a tag (i.e. two subsequent `TODO` comments
			// will be split).
			for next := c.Node.NextSibling(); ; next = next.NextSibling() {
				if next.Type() != "comment" {
					break
				}

				v, err := parseComment(ctx, []byte(next.Content(source)))
				if err != nil {
					break
				}

				if v.Tag != "" {
					break
				}

				comment.Source += "\n" + v.Source
				comment.Issues = append(comment.Issues, v.Issues...)
				comment.End = Point{
					Row:    next.EndPoint().Row,
					Column: next.EndPoint().Column,
					Byte:   next.EndByte(),
				}
			}

			// NOTE(daniel): find the parent function / method.
			var (
				parent          *sitter.Node
				prefix, postfix string
			)

			for parent = c.Node.Parent(); parent != nil; parent = parent.Parent() {
				// TODO(daniel): should we treat `func_literal` as a parent?
				switch parent.Type() {
				case "function_declaration", "method_declaration":
					for i := range parent.ChildCount() {
						child := parent.Child(int(i))

						if child.Type() == "block" {
							break
						}

						comment.Context += string(child.Content(source)) + " "
					}

					prefix = "{\n    // ...\n"
					postfix = "\n    // ...\n}"
				case "source_file":
					// NOTE(daniel): the top-level is always a `source_file`.
					comment.Context = string(parent.Child(0).Content(source))
				default:
					continue
				}

				break
			}

			// NOTE(daniel): collect some number of lines of context around the comment,
			// but stay within the parent function / method.
			start := c.Node.StartPoint()
			start.Row = max(start.Row-contextLines, parent.StartPoint().Row)

			end := c.Node.EndPoint()
			end.Row = min(end.Row+contextLines, parent.EndPoint().Row)

			lines := strings.Split(string(source), "\n")

			comment.Context += prefix

			for i := start.Row; i < end.Row; i++ {
				comment.Context += lines[i] + "\n"
			}

			comment.Context += postfix

			result = append(result, *comment)
		}
	}

	return result, nil
}

func main() {
	filepath := "main.go"

	if len(os.Args) == 2 {
		filepath = os.Args[1]
	}
	ctx := context.Background()

	source, err := os.ReadFile(filepath)
	if err != nil {
		panic(err)
	}

	comments, err := parseGo(ctx, filepath, source)
	if err != nil {
		panic(err)
	}

	bs, err := json.MarshalIndent(comments, "", "  ")
	if err != nil {
		panic(err)
	}

	fmt.Println(string(bs))
}

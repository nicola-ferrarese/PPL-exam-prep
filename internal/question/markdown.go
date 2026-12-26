package question

import (
	"fmt"
	"iter"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
)

// This file holds small helpers for goldmark's syntax tree. A Markdown document
// is a tree of blocks (paragraph, list) that contain inline nodes (text, link).

// markdown is safe for concurrent use. Its renderer never outputs raw HTML.
var markdown = goldmark.New(goldmark.WithExtensions(extension.TaskList))

// children iterates over the direct children of n.
func children(n ast.Node) iter.Seq[ast.Node] {
	return func(yield func(ast.Node) bool) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			if !yield(c) {
				return
			}
		}
	}
}

// descendants iterates over n and everything below it.
func descendants(n ast.Node) iter.Seq[ast.Node] {
	return func(yield func(ast.Node) bool) {
		visit(n, yield)
	}
}

func visit(n ast.Node, yield func(ast.Node) bool) bool {
	if !yield(n) {
		return false
	}
	for c := range children(n) {
		if !visit(c, yield) {
			return false
		}
	}
	return true
}

// standaloneImage returns the image in a paragraph that holds nothing else.
func standaloneImage(block ast.Node) *ast.Image {
	if block.Kind() != ast.KindParagraph || block.ChildCount() != 1 {
		return nil
	}
	img, _ := block.FirstChild().(*ast.Image)
	return img
}

// isOptionList reports whether block is a list with at least one checkbox.
func isOptionList(block ast.Node) bool {
	if block.Kind() != ast.KindList {
		return false
	}
	for item := range children(block) {
		if checkBox(item) != nil {
			return true
		}
	}
	return false
}

// checkBox returns the "[ ]" or "[x]" at the start of a list item, or nil.
func checkBox(item ast.Node) *extast.TaskCheckBox {
	line := item.FirstChild()
	if line == nil {
		return nil
	}
	box, _ := line.FirstChild().(*extast.TaskCheckBox)
	return box
}

// plainText returns the text below n without any formatting.
func plainText(n ast.Node, source []byte) string {
	var sb strings.Builder
	for d := range descendants(n) {
		if t, ok := d.(*ast.Text); ok {
			sb.Write(t.Value(source))
		}
	}
	return sb.String()
}

func (p *parser) render(n ast.Node) string {
	var sb strings.Builder
	if err := markdown.Renderer().Render(&sb, p.body, n); err != nil {
		// Writing to a strings.Builder cannot fail, so this is a bug.
		panic(fmt.Sprintf("render markdown: %v", err))
	}
	return sb.String()
}

func (p *parser) renderChildren(n ast.Node) string {
	var sb strings.Builder
	for c := range children(n) {
		sb.WriteString(p.render(c))
	}
	return strings.TrimSpace(sb.String())
}

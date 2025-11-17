package tree_sitter_java_orchard_test

import (
	"testing"

	tree_sitter_java_orchard "codeberg.org/grammar-orchard/tree-sitter-java-orchard/bindings/go"
	tree_sitter "github.com/tree-sitter/go-tree-sitter"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_java_orchard.Language())
	if language == nil {
		t.Errorf("Error loading Java grammar")
	}
}

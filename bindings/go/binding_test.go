package tree_sitter_nqc_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_nqc "github.com/tree-sitter-grammars/tree-sitter-nqc/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_nqc.Language())
	if language == nil {
		t.Errorf("Error loading NQC grammar")
	}
}

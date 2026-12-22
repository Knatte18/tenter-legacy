// comment_length_test.go bounds the length of the comment blocks in the module's Go files.

package tenter

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// maxCommentLines is the most lines a comment block may hold.
// A longer one usually retells the implementation or repeats the docs, and goes stale.
const maxCommentLines = 15

// TestNoCommentBlockInTheModuleIsLongerThanTheLimit fails on each comment block longer than maxCommentLines.
// It measures length alone, and a blank line ends a block.
func TestNoCommentBlockInTheModuleIsLongerThanTheLimit(t *testing.T) {
	t.Parallel()
	const moduleRoot = ".."
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			// The go command takes no package from such a directory either.
			if path != moduleRoot && strings.ContainsAny(entry.Name()[:1], "._") {
				return fs.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, block := range file.Comments {
			first, last := files.Position(block.Pos()).Line, files.Position(block.End()).Line
			if lines := last - first + 1; lines > maxCommentLines {
				t.Errorf("%s:%d: the comment block holds %d lines, want at most %d; "+
					"state what a caller needs, and leave the rest to the code or docs/", path, first, lines, maxCommentLines)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk the module's Go files: %v", err)
	}
}

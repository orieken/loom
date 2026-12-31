package factory

import "bytes"

// A claim snapshot is the run's spec, and the run binds every completed
// stage to its digest (review item I-1). The order's budget is not part of
// what a stage derives from: the supervisor passes it to `loom run` as
// flags (see runArgs). So an edit that only raises the budget must not
// change the snapshot, or the run re-does every stage it already finished
// and spends the raised budget doing it.

const frontmatterFence = "---"

// keepsSnapshot reports whether an existing snapshot can stand for the
// order's new content: the two differ in nothing but the budget block.
func keepsSnapshot(existing, updated []byte) bool {
	return bytes.Equal(withoutBudget(existing), withoutBudget(updated))
}

// withoutBudget drops the top-level `budget:` key and its indented lines
// from the order's frontmatter. The body is left as it is.
func withoutBudget(content []byte) []byte {
	lines := bytes.SplitAfter(content, []byte("\n"))
	end := frontmatterEnd(lines)
	kept := make([][]byte, 0, len(lines))
	inBudget := false
	for index, line := range lines {
		inBudget = index < end && startsBudget(bytes.TrimRight(line, "\r\n"), inBudget)
		if !inBudget {
			kept = append(kept, line)
		}
	}
	return bytes.Join(kept, nil)
}

// frontmatterEnd is the index of the closing fence, or 0 when the content
// opens with no frontmatter or never closes it.
func frontmatterEnd(lines [][]byte) int {
	if len(lines) == 0 || !isFence(lines[0]) {
		return 0
	}
	for index := 1; index < len(lines); index++ {
		if isFence(lines[index]) {
			return index
		}
	}
	return 0
}

// startsBudget reports whether a frontmatter line belongs to the budget
// block: its key line, or an indented line that follows it.
func startsBudget(line []byte, inBudget bool) bool {
	if bytes.HasPrefix(line, []byte("budget:")) {
		return true
	}
	isIndented := len(line) > 0 && (line[0] == ' ' || line[0] == '\t')
	return inBudget && isIndented
}

func isFence(line []byte) bool { return string(bytes.TrimRight(line, "\r\n")) == frontmatterFence }

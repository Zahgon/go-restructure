// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// backtrack is a regular expression search with submatch
// tracking for small regular expressions and texts. It allocates
// a bit vector with (length of input) * (length of prog) bits,
// to make sure it never explores the same (character position, instruction)
// state multiple times. This limits the search to run in time linear in
// the length of the test.
//
// backtrack is a fast replacement for the NFA code on small
// regexps when onepass cannot be used.

package regex

import "regexp/syntax"

// A job is an entry on the backtracker's job stack. It holds
// the instruction pc and the position in the input.
type job struct {
	pc  uint32
	arg int
	pos int
}

const (
	visitedBits        = 32
	maxBacktrackProg   = 500        // len(prog.Inst) <= max
	maxBacktrackVector = 256 * 1024 // bit vector size <= max (bits)
)

// bitState holds state for the backtracker.
type bitState struct {
	prog *syntax.Prog

	end     int
	cap     []int
	input   input
	jobs    []job
	visited []uint32
}

var notBacktrack *bitState = nil

// maxBitStateLen returns the maximum length of a string to search with
// the backtracker using prog.
func maxBitStateLen(prog *syntax.Prog) int { _ = "STUB: not implemented"; return 0 }

// newBitState returns a new bitState for the given prog,
// or notBacktrack if the size of the prog exceeds the maximum size that
// the backtracker will be run for.
func newBitState(prog *syntax.Prog) *bitState { _ = "STUB: not implemented"; return nil }

// shouldBacktrack reports whether the program is too
// long for the backtracker to run.
func shouldBacktrack(prog *syntax.Prog) bool { _ = "STUB: not implemented"; return false }

// reset resets the state of the backtracker.
// end is the end position in the input.
// ncap is the number of captures.
func (b *bitState) reset(end int, ncap int) { _ = "STUB: not implemented"; return }

// shouldVisit reports whether the combination of (pc, pos) has not
// been visited yet.
func (b *bitState) shouldVisit(pc uint32, pos int) bool { _ = "STUB: not implemented"; return false }

// push pushes (pc, pos, arg) onto the job stack if it should be
// visited.
func (b *bitState) push(pc uint32, pos int, arg int) { _ = "STUB: not implemented"; return }

// Only check shouldVisit when arg == 0.
// When arg > 0, we are continuing a previous visit.

// tryBacktrack runs a backtracking search starting at pos.
func (m *machine) tryBacktrack(b *bitState, i input, pc uint32, pos int) bool {
	_ = "STUB: not implemented"
	return false
}

// Pop job off the stack.

// Optimization: rather than push and pop,
// code that is going to Push and continue
// the loop simply updates ip, p, and arg
// and jumps to CheckAndLoop.  We have to
// do the ShouldVisit check that Push
// would have, but we avoid the stack
// manipulation.

// Cannot just
//   b.push(inst.Out, pos, 0)
//   b.push(inst.Arg, pos, 0)
// If during the processing of inst.Out, we encounter
// inst.Arg via another path, we want to process it then.
// Pushing it here will inhibit that. Instead, re-push
// inst with arg==1 as a reminder to push inst.Arg out
// later.

// Finished inst.Out; try inst.Arg.

// One opcode consumes runes; the other leads to match.

// inst.Arg is the match.

// inst.Out is the match - non-greedy

// Capture pos to register, but save old value.
// come back when we're done.

// Finished inst.Out; restore the old value.

// We found a match. If the caller doesn't care
// where the match is, no point going further.

// Record best match so far.
// Only need to check end point, because this entire
// call is only considering one start position.

// If going for first match, we're done.

// If we used the entire text, no longer match is possible.

// Otherwise, continue on in hope of a longer match.

// backtrack runs a backtracking search of prog on the input starting at pos.
func (m *machine) backtrack(i input, pos int, end int, ncap int) bool {
	_ = "STUB: not implemented"
	return false
}

// impossible

// Anchored match, past beginning of text.

// Anchored search must start at the beginning of the input

// Unanchored search, starting from each possible text position.
// Notice that we have to try the empty string at the end of
// the text, so the loop condition is pos <= end, not pos < end.
// This looks like it's quadratic in the size of the text,
// but we are not clearing visited between calls to TrySearch,
// so no work is duplicated and it ends up still being linear.

// Match requires literal prefix; fast search for it.

// Match must be leftmost; done.

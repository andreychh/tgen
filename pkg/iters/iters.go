/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package iters provides functions for transforming and querying sequences.
package iters

import "iter"

// NewMappedSeq returns a sequence that yields f(a) for each a in seq.
func NewMappedSeq[A, B any](seq iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(yield func(B) bool) {
		for a := range seq {
			if !yield(f(a)) {
				return
			}
		}
	}
}

// NewMergedSeq returns a sequence that yields the elements of each input
// sequence in turn.
func NewMergedSeq[A any](seqs ...iter.Seq[A]) iter.Seq[A] {
	return func(yield func(A) bool) {
		for _, seq := range seqs {
			for a := range seq {
				if !yield(a) {
					return
				}
			}
		}
	}
}

// NewFilteredSeq returns a sequence that yields each element of seq for which
// f returns true.
func NewFilteredSeq[A any](seq iter.Seq[A], f func(A) bool) iter.Seq[A] {
	return func(yield func(A) bool) {
		for a := range seq {
			if !f(a) {
				continue
			}
			if !yield(a) {
				return
			}
		}
	}
}

// IsEmpty reports whether seq yields no elements. It stops at the first
// element.
func IsEmpty[A any](seq iter.Seq[A]) bool {
	for range seq {
		return false
	}
	return true
}

// IsAny reports whether f returns true for any element of seq. It stops at the
// first match.
func IsAny[A any](seq iter.Seq[A], f func(A) bool) bool {
	for a := range seq {
		if f(a) {
			return true
		}
	}
	return false
}

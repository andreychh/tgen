/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package slices provides functions for transforming slices.
package slices

// NewMapped returns a new slice whose element at index i is f(s[i]).
func NewMapped[A, B any](s []A, f func(A) B) []B {
	res := make([]B, len(s))
	for i, a := range s {
		res[i] = f(a)
	}
	return res
}

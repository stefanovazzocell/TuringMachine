package game_test

import (
	"slices"
	"testing"

	"github.com/stefanovazzocell/TuringMachine/src/turingmachine/game"
)

func TestCodeMask(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		law      *game.Law
		code     game.Code
		expected bool
	}{
		{game.Criterias[0].Laws[0], game.CodeFromNumbers(1, 1, 1), true},  // △ = 1
		{game.Criterias[1].Laws[0], game.CodeFromNumbers(5, 1, 1), false}, // △ < 3
		{game.Criterias[9].Laws[1], game.CodeFromNumbers(5, 4, 5), true},  // one 4
	}

	for i, testCase := range testCases {
		mask := testCase.law.Mask

		codes := mask.GetAllCodes()
		if slices.Contains(codes, testCase.code) != testCase.expected {
			t.Errorf("[%d] Law(%d).Mask.GetAllCodes() contains code(%s) expected to be %v but got opposite",
				i, testCase.law.Id, testCase.code.String(), testCase.expected)
		}

		for _, code := range codes {
			if !mask.Check(code) {
				t.Errorf("[%d] Law(%d).Mask.GetAllCodes() included code(%s) but doesn't pass the Check()",
					i, testCase.law.Id, code)
			}
			valid, ok := game.CheckCode(testCase.law.Id, code)
			if !valid || !ok {
				t.Errorf("[%d] Law(%d).Mask.GetAllCodes() included code(%s) but CheckCode() returned (%v, %v)",
					i, testCase.law.Id, code, valid, ok)
			}
		}
	}
}

func TestCodeMaskBoundary335(t *testing.T) {
	t.Parallel()

	// Code 335 has index 64 (the first bit of CodeMask.hi).
	code335 := game.CodeFromNumbers(3, 3, 5)
	if code335.GetIndex() != 64 {
		t.Fatalf("expected code 335 to have index 64, got %d", code335.GetIndex())
	}

	if !game.BaseMask.Check(code335) {
		t.Fatalf("BaseMask.Check(335) = false, want true")
	}

	// Verify against laws where 335 is expected to match or not match:
	// Criteria 0, Law 0: △ = 1 -> false for 335
	// Criteria 0, Law 1: △ > 1 -> true for 335
	// Criteria 1, Law 1: △ = 3 -> true for 335
	// Criteria 1, Law 2: △ > 3 -> false for 335
	cases := []struct {
		law      *game.Law
		expected bool
	}{
		{game.Criterias[0].Laws[0], false},
		{game.Criterias[0].Laws[1], true},
		{game.Criterias[1].Laws[1], true},
		{game.Criterias[1].Laws[2], false},
	}

	for _, tc := range cases {
		if got := tc.law.Mask.Check(code335); got != tc.expected {
			t.Errorf("Law(%d).Mask.Check(335) = %v, want %v", tc.law.Id, got, tc.expected)
		}
		valid, ok := game.CheckCode(tc.law.Id, code335)
		if !ok || valid != tc.expected {
			t.Errorf("CheckCode(%d, 335) = (%v, %v), want (%v, true)", tc.law.Id, valid, ok, tc.expected)
		}
	}
}

// Package day05 solves https://adventofcode.com/2026/day/5
package day05

import (
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

type Action int

const (
	Nothing Action = iota
	Multiply
	Append
	Divide
	Replace
	Bksp
	Oct
)

type button struct {
	Op  Action
	nb  int
	nbC int
}

func parseInput(input []string) []button {
	buttons := []button{}

	for _, line := range input {
		for field := range strings.FieldsSeq(line) {
			field = strings.Trim(field, "[]")
			if strings.Contains(field, "*") {
				buttons = append(buttons, button{Multiply, cast.ToInt(field[1:]), 0})
			} else if strings.Contains(field, "/") {
				buttons = append(buttons, button{Divide, cast.ToInt(field[1:]), 0})
			} else if strings.Contains(field, "->") {
				parts := strings.Split(field, "->")
				buttons = append(buttons, button{Replace, cast.ToInt(parts[0]), cast.ToInt(parts[1])})
			} else if strings.Contains(field, "oct") {
				buttons = append(buttons, button{Oct, 0, 0})
			} else if strings.Contains(field, "bksp") {
				buttons = append(buttons, button{Bksp, 0, 0})
			} else {
				buttons = append(buttons, button{Append, cast.ToInt(field), 0})
			}

		}
	}

	return buttons
}

func computeAction(nb int, b button) int {
	switch b.Op {
	case Multiply:
		return nb * b.nb
	case Append:
		if nb == 0 {
			return b.nb
		}
		return nb*10 + b.nb
	case Divide:
		return nb / b.nb
	case Replace:
		return replaceDigit(nb, b.nb, b.nbC)
	case Bksp:
		return nb / 10
	case Oct:
		return toOctalDigits(nb)
	}
	return nb
}

func replaceDigit(n, from, to int) int {
	if n == 0 {
		if from == 0 {
			return to
		}
		return 0
	}

	result, place := 0, 1
	for n > 0 {
		digit := n % 10
		if digit == from {
			digit = to
		}
		result += digit * place
		place *= 10
		n /= 10
	}
	return result
}

func toOctalDigits(n int) int {
	result, place := 0, 1
	for n > 0 {
		result += (n % 8) * place
		place *= 10
		n /= 8
	}
	return result
}

func explorer(buttons []button, nbInput int, alreadyComputed map[int]bool, level int) {
	if level == 0 {
		return
	}

	for _, but := range buttons {
		nb := computeAction(nbInput, but)
		alreadyComputed[nb] = true
		explorer(buttons, nb, alreadyComputed, level-1)
	}
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result := 0
	buttons := parseInput(input)

	allNbs := make(map[int]bool)
	explorer(buttons, 0, allNbs, 3)

	for k := range allNbs {
		result += k
	}

	return strconv.Itoa(result)
}

const screenSize = 10000

func explorerPart2(buttons []button, nbInput int, seen []bool) int {
	sum := 0
	for _, but := range buttons {
		nb := computeAction(nbInput, but)
		if nb >= screenSize || seen[nb] {
			continue
		}

		seen[nb] = true
		sum += nb + explorerPart2(buttons, nb, seen)
	}
	return sum
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	buttons := parseInput(input)

	seen := make([]bool, screenSize)
	seen[0] = true
	return strconv.Itoa(explorerPart2(buttons, 0, seen))
}

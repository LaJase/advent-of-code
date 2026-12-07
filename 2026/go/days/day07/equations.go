package day07

import (
	"fmt"
	"maps"
	"math/big"
	"slices"

	"github.com/LaJase/advent-of-code/shared/go/grid"
)

// equation is a linear equation on one axis:
//
//	sum of coefs[name] * name = constant
//
// For example "D is between E and B" becomes 2*D - E - B = 0.
// big.Rat keeps the fractions exact: halves appear as soon as we divide.
type equation struct {
	coefs    map[string]*big.Rat
	constant *big.Rat
}

func newEquation(constant int) equation {
	return equation{
		coefs:    map[string]*big.Rat{},
		constant: big.NewRat(int64(constant), 1),
	}
}

// add adds k*name to the left side. A coefficient that becomes 0 is
// removed, so len(e.coefs) is always the number of unknowns left.
func (e equation) add(name string, k int64) {
	c, ok := e.coefs[name]
	if !ok {
		c = new(big.Rat)
		e.coefs[name] = c
	}
	c.Add(c, big.NewRat(k, 1))
	if c.Sign() == 0 {
		delete(e.coefs, name)
	}
}

// subScaled replaces e with e - k*o: this is how a variable is
// "replaced everywhere" when o is the isolated equation of that variable.
func (e equation) subScaled(k *big.Rat, o equation) equation {
	for name, oc := range o.coefs {
		c, ok := e.coefs[name]
		if !ok {
			c = new(big.Rat)
			e.coefs[name] = c
		}
		c.Sub(c, new(big.Rat).Mul(k, oc))
		if c.Sign() == 0 {
			delete(e.coefs, name)
		}
	}
	e.constant = new(big.Rat).Sub(e.constant, new(big.Rat).Mul(k, o.constant))
	return e
}

// divide divides both sides by k, so that the coefficient of the
// isolated variable becomes 1.
func (e equation) divide(k *big.Rat) equation {
	for _, c := range e.coefs {
		c.Quo(c, k)
	}
	e.constant = new(big.Rat).Quo(e.constant, k)
	return e
}

// toEquation turns one rule into its equation on one axis. axis picks the
// coordinate to use: p.R for the x axis, p.C for the y axis.
func toEquation(r rule, axis func(grid.Point) int) equation {
	switch r.kind {
	case at: // name = value
		e := newEquation(axis(r.point))
		e.add(r.name, 1)
		return e
	case from: // name - dep = offset
		e := newEquation(axis(r.point))
		e.add(r.name, 1)
		e.add(r.depends[0], -1)
		return e
	case between: // 2*name - a - b = 0
		e := newEquation(0)
		e.add(r.name, 2)
		e.add(r.depends[0], -1)
		e.add(r.depends[1], -1)
		return e
	default:
		panic(fmt.Sprintf("unknown rule kind: %v", r))
	}
}

// solve runs a Gauss-Jordan elimination on the equations.
//
// It returns, for each eliminated variable, its isolated equation:
// coefficient 1 on that variable, and no other eliminated variable inside.
// A variable is known when its equation contains nothing else.
func solve(equations []equation) map[string]equation {
	isolated := map[string]equation{}

	for _, e := range equations {
		// 1. Replace every variable already isolated by its equation.
		// The names are copied first because subScaled changes e.coefs.
		for _, name := range slices.Collect(maps.Keys(e.coefs)) {
			if iso, ok := isolated[name]; ok {
				if k, ok := e.coefs[name]; ok {
					e = e.subScaled(new(big.Rat).Set(k), iso)
				}
			}
		}

		// 2. Nothing left: the equation was a consequence of the others.
		if len(e.coefs) == 0 {
			if e.constant.Sign() != 0 {
				panic("the equations contradict each other")
			}
			continue
		}

		// 3. Isolate one of the remaining variables.
		var pivot string
		for name := range e.coefs {
			pivot = name
			break
		}
		e = e.divide(new(big.Rat).Set(e.coefs[pivot]))

		// 4. Replace it in every equation isolated before.
		for name, iso := range isolated {
			if k, ok := iso.coefs[pivot]; ok {
				isolated[name] = iso.subScaled(new(big.Rat).Set(k), e)
			}
		}

		isolated[pivot] = e
	}

	return isolated
}

// solveFor returns the coordinate of name on one axis.
// It panics if the equations do not fix a single integer value.
func solveFor(name string, rules map[string][]rule, axis func(grid.Point) int) int {
	var equations []equation
	for _, list := range rules {
		for _, r := range list {
			equations = append(equations, toEquation(r, axis))
		}
	}

	e, ok := solve(equations)[name]
	if !ok || len(e.coefs) != 1 {
		panic(fmt.Sprintf("the position of %s is not fixed by the rules", name))
	}
	if !e.constant.IsInt() {
		panic(fmt.Sprintf("%s is at %s, not an integer", name, e.constant))
	}
	return int(e.constant.Num().Int64())
}

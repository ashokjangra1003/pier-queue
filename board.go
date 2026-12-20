package main

import (
	"fmt"
	"sort"
)

type Result struct {
	Waiting  []int `json:"waiting"`
	Unserved int   `json:"unserved"`
}

type Input struct {
	Arrivals []int   `json:"arrivals"`
	Sailings [][]int `json:"sailings"`
}

// Board estimates how many people remain at a ferry pier after each sailing.
func Board(in Input) (Result, error) {
	var zero Result
	if !sort.IntsAreSorted(in.Arrivals) || len(in.Arrivals) > 0 && in.Arrivals[0] < 0 {
		return zero, fmt.Errorf("check arrivals")
	}
	out := Result{Waiting: []int{}}
	arrived, boarded, prev := 0, 0, 0
	for _, s := range in.Sailings {
		if len(s) != 2 || s[0] < prev || s[1] < 0 {
			return zero, fmt.Errorf("invalid sailing")
		}
		prev = s[0]
		for arrived < len(in.Arrivals) && in.Arrivals[arrived] <= s[0] {
			arrived++
		}
		boarded += min(arrived-boarded, s[1])
		out.Waiting = append(out.Waiting, arrived-boarded)
	}
	out.Unserved = len(in.Arrivals) - boarded
	return out, nil
}

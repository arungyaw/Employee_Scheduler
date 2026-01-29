package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strings"
)

/*
Domain constants.

Days defines the weekly scheduling horizon.
Shifts defines the valid shift domain.
*/
var Days = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
var Shifts = []string{"morning", "afternoon", "evening"}

var ShiftSet = map[string]bool{
	"morning":   true,
	"afternoon": true,
	"evening":   true,
}

/*
Staffing constraints.

MinPerShift is specified by the prompt.
MaxPerShift is not specified; we define it to operationalize "shift is full".
*/
const MinPerShift = 2
const MaxPerShift = 4

// Schedule encodes schedule[day][shift] -> list of employee names.
type Schedule map[string]map[string][]string

/*
Normalized scheduler input.

Preferences[emp][day] is always a ranked list of shifts, even if JSON provides a single string.
*/
type InputData struct {
	Employees   []string
	Preferences map[string]map[string][]string
}

// rawInput models the JSON while preserving flexible preference value types (string or []string).
type rawInput struct {
	Employees   []string                              `json:"employees"`
	Preferences map[string]map[string]json.RawMessage `json:"preferences"`
}

func normalizeRankedPreference(raw json.RawMessage, emp string, day string) ([]string, error) {
	// Attempt core format first: single string.
	var single string
	if err := json.Unmarshal(raw, &single); err == nil {
		single = strings.TrimSpace(strings.ToLower(single))
		if !ShiftSet[single] {
			return nil, fmt.Errorf("invalid shift '%s' for employee=%s, day=%s", single, emp, day)
		}
		return []string{single}, nil
	}

	// Attempt bonus format next: ranked list of strings.
	var ranked []string
	if err := json.Unmarshal(raw, &ranked); err == nil {
		if len(ranked) == 0 {
			return nil, fmt.Errorf("empty ranked preference for employee=%s, day=%s", emp, day)
		}

		seen := map[string]bool{}
		clean := []string{}

		for _, s := range ranked {
			s = strings.TrimSpace(strings.ToLower(s))
			if !ShiftSet[s] {
				return nil, fmt.Errorf("invalid shift '%s' for employee=%s, day=%s", s, emp, day)
			}
			if !seen[s] {
				seen[s] = true
				clean = append(clean, s)
			}
		}

		if len(clean) == 0 {
			return nil, fmt.Errorf("empty ranked preference after normalization for employee=%s, day=%s", emp, day)
		}

		return clean, nil
	}

	return nil, fmt.Errorf("invalid preference type for employee=%s, day=%s (must be string or []string)", emp, day)
}

func loadInput(path string) (*InputData, error) {
	rawBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read input file: %w", err)
	}

	var r rawInput
	if err := json.Unmarshal(rawBytes, &r); err != nil {
		return nil, fmt.Errorf("invalid JSON format: %w", err)
	}

	if len(r.Employees) == 0 {
		return nil, fmt.Errorf("'employees' must contain at least one entry")
	}
	if r.Preferences == nil {
		return nil, fmt.Errorf("'preferences' object is required")
	}

	// Enforce unique, non-empty employee identifiers.
	seen := map[string]bool{}
	employees := make([]string, 0, len(r.Employees))
	for _, e := range r.Employees {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if seen[e] {
			return nil, fmt.Errorf("duplicate employee name detected: %s", e)
		}
		seen[e] = true
		employees = append(employees, e)
	}

	normalized := make(map[string]map[string][]string, len(employees))

	// Normalize preferences to ranked lists for uniform scheduling logic.
	for _, emp := range employees {
		empPrefsRaw, ok := r.Preferences[emp]
		if !ok || empPrefsRaw == nil {
			return nil, fmt.Errorf("missing preferences for employee: %s", emp)
		}

		normalized[emp] = make(map[string][]string, len(Days))
		for _, day := range Days {
			rawVal, ok := empPrefsRaw[day]
			if !ok {
				return nil, fmt.Errorf("missing preference: employee=%s, day=%s", emp, day)
			}
			ranked, err := normalizeRankedPreference(rawVal, emp, day)
			if err != nil {
				return nil, err
			}
			normalized[emp][day] = ranked
		}
	}

	return &InputData{Employees: employees, Preferences: normalized}, nil
}

func initSchedule() Schedule {
	// Pre-create all day/shift keys for deterministic output and to prevent nil-map errors.
	schedule := make(Schedule)
	for _, day := range Days {
		schedule[day] = make(map[string][]string)
		for _, shift := range Shifts {
			schedule[day][shift] = []string{}
		}
	}
	return schedule
}

// Tracking for hard constraints: max 5 days/week, max 1 shift/day.
func initTracking(employees []string) (map[string]int, map[string]map[string]bool) {
	daysWorkedCount := make(map[string]int, len(employees))
	workedDays := make(map[string]map[string]bool, len(employees))
	for _, emp := range employees {
		daysWorkedCount[emp] = 0
		workedDays[emp] = map[string]bool{}
	}
	return daysWorkedCount, workedDays
}

func isShiftFull(schedule Schedule, day, shift string) bool {
	return len(schedule[day][shift]) >= MaxPerShift
}

func canAssign(emp, day string, daysWorkedCount map[string]int, workedDays map[string]map[string]bool) bool {
	if workedDays[emp][day] {
		return false
	}
	if daysWorkedCount[emp] >= 5 {
		return false
	}
	return true
}

func tryAssign(emp, day, shift string, schedule Schedule, daysWorkedCount map[string]int, workedDays map[string]map[string]bool) bool {
	if !canAssign(emp, day, daysWorkedCount, workedDays) {
		return false
	}
	if isShiftFull(schedule, day, shift) {
		return false
	}
	schedule[day][shift] = append(schedule[day][shift], emp)
	workedDays[emp][day] = true
	daysWorkedCount[emp]++
	return true
}

// Next-day conflict resolution using ranked order (supports the prompt's "same or next day" rule).
func resolveNextDayRanked(emp string, dayIndex int, ranked []string, schedule Schedule, daysWorkedCount map[string]int, workedDays map[string]map[string]bool) (string, string, bool) {
	if dayIndex+1 >= len(Days) {
		return "", "", false
	}
	nextDay := Days[dayIndex+1]

	for _, shift := range ranked {
		if tryAssign(emp, nextDay, shift, schedule, daysWorkedCount, workedDays) {
			return nextDay, shift, true
		}
	}

	inRank := map[string]bool{}
	for _, s := range ranked {
		inRank[s] = true
	}
	for _, shift := range Shifts {
		if inRank[shift] {
			continue
		}
		if tryAssign(emp, nextDay, shift, schedule, daysWorkedCount, workedDays) {
			return nextDay, shift, true
		}
	}

	return "", "", false
}

func shuffleStrings(rng *rand.Rand, a []string) {
	for i := len(a) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		a[i], a[j] = a[j], a[i]
	}
}

// Coverage-first ranked assignment.
func assignRankedPreferencesCoverageFirst(
	employees []string,
	preferences map[string]map[string][]string,
	schedule Schedule,
	daysWorkedCount map[string]int,
	workedDays map[string]map[string]bool,
	rng *rand.Rand,
) {
	maxRankConsidered := len(Shifts) // up to 3 ranks in this domain

	for dayIndex, day := range Days {
		for _, shift := range Shifts {
			for len(schedule[day][shift]) < MinPerShift {

				if isShiftFull(schedule, day, shift) {
					fmt.Printf("WARNING: %s %s is full (MAX_PER_SHIFT=%d) but below minimum coverage (MIN_PER_SHIFT=%d).\n",
						day, shift, MaxPerShift, MinPerShift,
					)
					break
				}

				assignedThisSlot := false
				allRankedFull := true

				// Rank-widening selection: 1st choice pool -> 2nd -> 3rd.
				for rank := 0; rank < maxRankConsidered; rank++ {
					candidates := []string{}

					for _, emp := range employees {
						if !canAssign(emp, day, daysWorkedCount, workedDays) {
							continue
						}

						ranked := preferences[emp][day]
						if rank < len(ranked) && ranked[rank] == shift {
							candidates = append(candidates, emp)
							if !isShiftFull(schedule, day, shift) {
								allRankedFull = false
							}
						}
					}

					if len(candidates) > 0 {
						shuffleStrings(rng, candidates)
						for _, emp := range candidates {
							if tryAssign(emp, day, shift, schedule, daysWorkedCount, workedDays) {
								assignedThisSlot = true
								break
							}
						}
					}

					if assignedThisSlot {
						break
					}
				}

				if assignedThisSlot {
					continue
				}

				// If the failure looks like a shift-full conflict, try next-day resolution.
				if allRankedFull {
					movable := []string{}
					for _, emp := range employees {
						if canAssign(emp, day, daysWorkedCount, workedDays) {
							// Only consider employees who ranked this shift (at any rank).
							for _, s := range preferences[emp][day] {
								if s == shift {
									movable = append(movable, emp)
									break
								}
							}
						}
					}

					shuffleStrings(rng, movable)
					for _, emp := range movable {
						_, _, ok := resolveNextDayRanked(emp, dayIndex, preferences[emp][day], schedule, daysWorkedCount, workedDays)
						if ok {
							assignedThisSlot = true
							break
						}
					}

					if assignedThisSlot {
						continue
					}
				}

				// Final fallback: random eligible employee (preference-agnostic, but constraint-safe).
				fallback := []string{}
				for _, emp := range employees {
					if canAssign(emp, day, daysWorkedCount, workedDays) {
						fallback = append(fallback, emp)
					}
				}

				if len(fallback) == 0 {
					fmt.Printf("WARNING: Cannot reach minimum coverage for %s %s. Assigned=%d, required=%d.\n",
						day, shift, len(schedule[day][shift]), MinPerShift,
					)
					break
				}

				emp := fallback[rng.Intn(len(fallback))]
				if !tryAssign(emp, day, shift, schedule, daysWorkedCount, workedDays) {
					break
				}
			}
		}
	}
}

func printSchedule(schedule Schedule, title string) {
	fmt.Printf("\n      %s      \n\n", title)
	for _, day := range Days {
		fmt.Println(day)
		for _, shift := range Shifts {
			assigned := schedule[day][shift]
			if len(assigned) == 0 {
				fmt.Printf("  %-10s: (none)\n", strings.ToTitle(shift))
			} else {
				fmt.Printf("  %-10s: %s\n", strings.ToTitle(shift), strings.Join(assigned, ", "))
			}
		}
		fmt.Println()
	}
}

func main() {
	/*
		Usage:
		  go run main.go [input.json]

		If no argument is provided, default to input.json in current directory.
	*/
	inputPath := "input.json"
	if len(os.Args) >= 2 {
		inputPath = os.Args[1]
	}

	data, err := loadInput(inputPath)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	schedule := initSchedule()
	daysWorkedCount, workedDays := initTracking(data.Employees)

	// Fixed seed makes output reproducible for grading/debugging.
	rng := rand.New(rand.NewSource(42))

	// (bonus): coverage-first ranked assignment.
	assignRankedPreferencesCoverageFirst(data.Employees, data.Preferences, schedule, daysWorkedCount, workedDays, rng)

	fmt.Println("Scheduling complete (Go)")
	fmt.Printf("Configuration: MIN_PER_SHIFT=%d, MAX_PER_SHIFT=%d\n", MinPerShift, MaxPerShift)

	fmt.Println("Days worked per employee:")
	for _, emp := range data.Employees {
		fmt.Printf("  %s: %d days\n", emp, daysWorkedCount[emp])
	}

	printSchedule(schedule, "Final Weekly Schedule")
}

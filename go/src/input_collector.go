package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

/*
Domain constants.

Days defines the fixed weekly horizon.
ShiftSet defines allowed shift values to enforce domain correctness at input time.
*/
var Days = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

var ShiftSet = map[string]bool{
	"morning":   true,
	"afternoon": true,
	"evening":   true,
}

/*
InputData is the persisted schema written by the collector.

Preferences are stored as either:
- string shift values (core format), or
- ranked lists (bonus format)

To keep the collector simple and JSON-friendly, we store preference values as `any`.
The scheduler is responsible for normalizing these values safely.
*/
type InputData struct {
	Employees   []string                  `json:"employees"`
	Preferences map[string]map[string]any `json:"preferences"`
}

func promptYesNo(reader *bufio.Reader, prompt string) bool {
	for {
		fmt.Print(prompt)
		raw, _ := reader.ReadString('\n')
		ans := strings.TrimSpace(strings.ToLower(raw))
		if ans == "y" || ans == "yes" {
			return true
		}
		if ans == "n" || ans == "no" {
			return false
		}
		fmt.Println("Please enter y/n.")
	}
}

func promptShift(reader *bufio.Reader, day string) string {
	/*
		Prompts until a valid single shift is entered.
		This enforces the core preference format expected by the assignment.
	*/
	for {
		fmt.Printf("  %s shift (morning/afternoon/evening): ", day)
		raw, _ := reader.ReadString('\n')
		shift := strings.TrimSpace(strings.ToLower(raw))
		if ShiftSet[shift] {
			return shift
		}
		fmt.Println("    Invalid shift. Allowed: morning, afternoon, evening.")
	}
}

func promptRankedShifts(reader *bufio.Reader, day string) []string {
	/*
		Prompts for ranked preferences using a comma-separated list.
		Example: morning, evening, afternoon

		We validate shift domain and remove duplicates while preserving order.
	*/
	for {
		fmt.Printf("  %s ranked shifts (comma-separated): ", day)
		raw, _ := reader.ReadString('\n')
		raw = strings.TrimSpace(strings.ToLower(raw))

		parts := []string{}
		for _, p := range strings.Split(raw, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				parts = append(parts, p)
			}
		}

		if len(parts) == 0 {
			fmt.Println("    Please enter at least one shift.")
			continue
		}

		seen := map[string]bool{}
		clean := []string{}
		ok := true

		for _, s := range parts {
			if !ShiftSet[s] {
				ok = false
				break
			}
			if !seen[s] {
				seen[s] = true
				clean = append(clean, s)
			}
		}

		if !ok {
			fmt.Println("    Invalid shift detected. Allowed: morning, afternoon, evening.")
			continue
		}

		return clean
	}
}

func main() {
	/*
		Buffered input avoids common issues mixing Scanln and newline reads.
	*/
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\nEmployee Schedule Input Collector (Go)\n")

	var count int
	fmt.Print("How many employees (atleast 9 employees needed to fulfill assignment requirements) ? ")
	fmt.Scanln(&count)

	useRanked := promptYesNo(reader, "Use ranked preferences (bonus)? (y/n): ")

	input := InputData{
		Employees:   make([]string, 0, count),
		Preferences: make(map[string]map[string]any),
	}

	/*
		Collect employee identifiers and daily preferences.

		Overwriting input.json is intentional:
		each run represents a new scheduling scenario, and the scheduler should
		consume the most recent input.
	*/
	for i := 0; i < count; i++ {
		fmt.Printf("\nEmployee %d name: ", i+1)
		nameRaw, _ := reader.ReadString('\n')
		name := strings.TrimSpace(nameRaw)
		if name == "" {
			fmt.Println("Employee name cannot be empty.")
			return
		}

		// Enforce uniqueness at input time to prevent JSON key collisions.
		if _, exists := input.Preferences[name]; exists {
			fmt.Println("Duplicate employee name detected. Names must be unique.")
			return
		}

		input.Employees = append(input.Employees, name)
		input.Preferences[name] = make(map[string]any)

		fmt.Printf("Enter shift preferences for %s:\n", name)
		for _, day := range Days {
			if useRanked {
				input.Preferences[name][day] = promptRankedShifts(reader, day)
			} else {
				input.Preferences[name][day] = promptShift(reader, day)
			}
		}
	}

	file, err := os.Create("input.json")
	if err != nil {
		fmt.Println("Error creating input.json:", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(input); err != nil {
		fmt.Println("Error writing JSON:", err)
		return
	}

	fmt.Println("\nInput collection complete.")
	fmt.Println("Saved: input.json")
	fmt.Println("Next: run the scheduler using input.json.")
}

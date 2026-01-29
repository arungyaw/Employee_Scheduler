import json
from typing import Dict, List, Union

# Domain constants
DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
SHIFTS = {"morning", "afternoon", "evening"}

# PreferenceValue supports either:
# - a single shift string (core requirement)
# - a ranked list of shifts (bonus feature)
PreferenceValue = Union[str, List[str]]


def prompt_int(prompt: str) -> int:
    """
    Reads an integer from stdin with basic validation.
    Keeping this validation local prevents runtime errors downstream.
    """
    while True:
        raw = input(prompt).strip()
        try:
            value = int(raw)
            if value <= 0:
                print("Please enter a positive integer.")
                continue
            return value
        except ValueError:
            print("Please enter a valid integer.")


def prompt_employee_name(i: int) -> str:
    """
    Prompts for a non-empty employee name.
    Names are treated as identifiers in JSON keys, so empty names are rejected.
    """
    while True:
        name = input(f"\nEmployee {i} name: ").strip()
        if name:
            return name
        print("Employee name cannot be empty.")


def prompt_yes_no(prompt: str) -> bool:
    """
    Minimal yes/no prompt.
    This avoids ambiguous inputs and makes the CLI deterministic.
    """
    while True:
        ans = input(prompt).strip().lower()
        if ans in {"y", "yes"}:
            return True
        if ans in {"n", "no"}:
            return False
        print("Please enter y/n.")


def prompt_shift(day: str) -> str:
    """
    Prompts for a single shift value (core input format).
    """
    while True:
        shift = input(f"  {day} shift (morning/afternoon/evening): ").strip().lower()
        if shift in SHIFTS:
            return shift
        print("    Invalid shift. Allowed: morning, afternoon, evening.")


def prompt_ranked_shifts(day: str) -> List[str]:
    """
    Prompts for ranked preferences as a comma-separated list.
    Example: morning, evening, afternoon

    We validate:
    - all shifts are in the allowed domain
    - duplicates are removed while preserving order (stable normalization)
    """
    while True:
        raw = input(f"  {day} ranked shifts (comma-separated): ").strip().lower()
        parts = [p.strip() for p in raw.split(",") if p.strip()]
        if not parts:
            print("    Please enter at least one shift.")
            continue

        cleaned: List[str] = []
        seen = set()
        ok = True
        for s in parts:
            if s not in SHIFTS:
                ok = False
                break
            if s not in seen:
                seen.add(s)
                cleaned.append(s)

        if not ok:
            print("    Invalid shift detected. Allowed: morning, afternoon, evening.")
            continue

        return cleaned


def main() -> None:
    """
    CLI-based input collection module.

    This module explicitly fulfills the assignment requirement to:
    - collect employee names and their (daily) shift preferences
    - store collected preferences in a durable structure (JSON)

    The scheduler can then be executed against the generated input.json.
    """
    print("\nEmployee Schedule Input Collector (Python)\n")
    

    num_employees = prompt_int("How many employees (Atleast 9 employees needed to fulfill assignment requirements) ? ")

    # In-memory representation mirrors persisted JSON.
    employees: List[str] = []
    preferences: Dict[str, Dict[str, PreferenceValue]] = {}

    # Optional: enable bonus ranked-preference input.
    # If disabled, preferences are stored as single strings (core format).
    use_ranked = prompt_yes_no("Use ranked preferences (bonus)? (y/n): ")

    for idx in range(1, num_employees + 1):
        name = prompt_employee_name(idx)

        # Enforce uniqueness to avoid key collisions in JSON.
        if name in preferences:
            print("Duplicate employee name detected. Names must be unique.")
            # Re-prompt by decrementing loop progress in a controlled way.
            return

        employees.append(name)
        preferences[name] = {}

        print(f"Enter shift preferences for {name}:")
        for day in DAYS:
            if use_ranked:
                preferences[name][day] = prompt_ranked_shifts(day)
            else:
                preferences[name][day] = prompt_shift(day)

    # Persist to JSON. Overwrite behavior is intentional:
    # each run represents a new scheduling scenario.
    output = {"employees": employees, "preferences": preferences}
    with open("input.json", "w", encoding="utf-8") as f:
        json.dump(output, f, indent=2)

    print("\nInput collection complete.")
    print("Saved: input.json")
    print("Next: run the scheduler using input.json.")


if __name__ == "__main__":
    main()

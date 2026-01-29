import json
import random
import sys
from pathlib import Path
from typing import Dict, List, Optional, Tuple, TypedDict, Union

# Domain constants
DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
SHIFTS = ["morning", "afternoon", "evening"]
SHIFT_SET = set(SHIFTS)

# Staffing constraints from prompt + explicit capacity definition.
MIN_PER_SHIFT = 2

# The prompt uses the phrase "preferred shift is full" but does not define capacity.
# We define a capacity ceiling so conflict detection is meaningful and testable.
MAX_PER_SHIFT = 4

PreferenceValue = Union[str, List[str]]
Schedule = Dict[str, Dict[str, List[str]]]


class InputData(TypedDict):
    """
    Normalized scheduler input.

    preferences[emp][day] is always normalized to a ranked list of shifts, even if
    the JSON provides a single string shift value.
    """
    employees: List[str]
    preferences: Dict[str, Dict[str, List[str]]]


def normalize_ranked_preference(value: PreferenceValue, emp: str, day: str) -> List[str]:
    """
    Normalizes preference values into a ranked list of shifts.

    Accepted forms:
    - "morning"
    - ["morning", "evening", "afternoon"]

    We validate the shift domain and remove duplicates while preserving order
    (stable normalization).
    """
    if isinstance(value, str):
        ranked = [value]
    elif isinstance(value, list) and all(isinstance(x, str) for x in value):
        ranked = value
    else:
        raise ValueError(f"Invalid preference type for employee={emp}, day={day} (must be string or list of strings).")

    cleaned: List[str] = []
    seen = set()
    for s in ranked:
        s = s.strip().lower()
        if s not in SHIFT_SET:
            raise ValueError(f"Invalid shift '{s}' for employee={emp}, day={day}. Allowed: {SHIFTS}")
        if s not in seen:
            seen.add(s)
            cleaned.append(s)

    if not cleaned:
        raise ValueError(f"Empty preference ranking for employee={emp}, day={day}.")
    return cleaned


def load_input(path: Path) -> InputData:
    """
    Loads and validates JSON input.

    Validation ensures:
    - employees list exists, contains unique non-empty names
    - preferences exist for every employee
    - each employee has entries for all 7 days
    - each preference value is a valid shift string or ranked list of shift strings

    Output is normalized so the scheduler can operate uniformly.
    """
    if not path.exists():
        raise FileNotFoundError(f"Input file not found: {path}")

    with path.open("r", encoding="utf-8") as f:
        raw = json.load(f)

    if "employees" not in raw or not isinstance(raw["employees"], list):
        raise ValueError("JSON must contain 'employees' as a list.")
    if "preferences" not in raw or not isinstance(raw["preferences"], dict):
        raise ValueError("JSON must contain 'preferences' as an object.")

    employees = [e.strip() for e in raw["employees"] if isinstance(e, str) and e.strip()]
    if not employees:
        raise ValueError("At least one employee is required.")
    if len(set(employees)) != len(employees):
        raise ValueError("Employee names must be unique.")

    prefs_raw = raw["preferences"]
    prefs_norm: Dict[str, Dict[str, List[str]]] = {}

    for emp in employees:
        if emp not in prefs_raw or not isinstance(prefs_raw[emp], dict):
            raise ValueError(f"Missing preferences for employee: {emp}")

        prefs_norm[emp] = {}
        for day in DAYS:
            if day not in prefs_raw[emp]:
                raise ValueError(f"Missing preference: employee={emp}, day={day}")
            prefs_norm[emp][day] = normalize_ranked_preference(prefs_raw[emp][day], emp, day)

    return {"employees": employees, "preferences": prefs_norm}


def init_schedule() -> Schedule:
    """
    Initializes schedule[day][shift] -> [].

    Pre-creating all keys avoids KeyError and yields deterministic printing order.
    """
    return {day: {shift: [] for shift in SHIFTS} for day in DAYS}


def init_tracking(employees: List[str]) -> Tuple[Dict[str, int], Dict[str, set[str]]]:
    """
    Constraint tracking structures:
    - days_worked_count[emp]: count of assigned days (enforces <= 5)
    - worked_days[emp]: set of days already worked (enforces <= 1 shift/day)
    """
    return {e: 0 for e in employees}, {e: set() for e in employees}


def is_shift_full(schedule: Schedule, day: str, shift: str) -> bool:
    """Capacity predicate used for "full shift" conflicts."""
    return len(schedule[day][shift]) >= MAX_PER_SHIFT


def can_assign(emp: str, day: str, days_worked_count: Dict[str, int], worked_days: Dict[str, set[str]]) -> bool:
    """Hard constraints from the prompt."""
    return (day not in worked_days[emp]) and (days_worked_count[emp] < 5)


def try_assign(
    emp: str,
    day: str,
    shift: str,
    schedule: Schedule,
    days_worked_count: Dict[str, int],
    worked_days: Dict[str, set[str]],
) -> bool:
    """
    Commits assignment only if:
    - employee is eligible (hard constraints)
    - shift is not full (capacity constraint)
    """
    if not can_assign(emp, day, days_worked_count, worked_days):
        return False
    if is_shift_full(schedule, day, shift):
        return False

    schedule[day][shift].append(emp)
    worked_days[emp].add(day)
    days_worked_count[emp] += 1
    return True


def resolve_next_day_ranked(
    emp: str,
    day_index: int,
    ranked: List[str],
    schedule: Schedule,
    days_worked_count: Dict[str, int],
    worked_days: Dict[str, set[str]],
) -> Optional[Tuple[str, str]]:
    """
    Implements the prompt's "same or next day" requirement for shift-full conflicts.
    This function handles the "next day" portion using ranked order to preserve preference.

    Returns (day, shift) if resolved; otherwise None.
    """
    if day_index + 1 >= len(DAYS):
        return None

    next_day = DAYS[day_index + 1]

    # Try ranked preferences first on the next day
    for shift in ranked:
        if try_assign(emp, next_day, shift, schedule, days_worked_count, worked_days):
            return (next_day, shift)

    # Defensive fallback: try any shift not explicitly ranked
    for shift in SHIFTS:
        if shift in ranked:
            continue
        if try_assign(emp, next_day, shift, schedule, days_worked_count, worked_days):
            return (next_day, shift)

    return None


def assign_ranked_preferences_coverage_first(
    employees: List[str],
    preferences: Dict[str, Dict[str, List[str]]],
    schedule: Schedule,
    days_worked_count: Dict[str, int],
    worked_days: Dict[str, set[str]],
    rng: random.Random,
) -> None:
    """
    (Bonus), heuristic: COVERAGE-FIRST.

    Algorithm (for each day and shift):
    1) Fill up to MIN_PER_SHIFT using employees who ranked that shift highest.
    2) If insufficient, widen to next ranks.
    3) If still insufficient, random eligible fallback.
    4) If ranked choices were capacity-blocked ("full"), attempt next-day resolution.
    """
    max_rank_considered = len(SHIFTS)  # at most 3 ranks exist in this domain

    for day_index, day in enumerate(DAYS):
        for shift in SHIFTS:
            while len(schedule[day][shift]) < MIN_PER_SHIFT:
                # If capacity contradicts required minimum, we log rather than violate constraints.
                if is_shift_full(schedule, day, shift):
                    print(
                        f"WARNING: {day} {shift} is full (MAX_PER_SHIFT={MAX_PER_SHIFT}) "
                        f"but below minimum coverage (MIN_PER_SHIFT={MIN_PER_SHIFT})."
                    )
                    break

                assigned_this_slot = False
                all_ranked_full = True  # tracks whether the problem is truly "shift full" across ranked matches

                # Rank-widening selection: 1st choice pool, then 2nd, then 3rd.
                for rank in range(max_rank_considered):
                    candidates: List[str] = []

                    for emp in employees:
                        if not can_assign(emp, day, days_worked_count, worked_days):
                            continue

                        ranked = preferences[emp][day]
                        if rank < len(ranked) and ranked[rank] == shift:
                            candidates.append(emp)
                            if not is_shift_full(schedule, day, shift):
                                all_ranked_full = False

                    if candidates:
                        rng.shuffle(candidates)
                        for emp in candidates:
                            if try_assign(emp, day, shift, schedule, days_worked_count, worked_days):
                                assigned_this_slot = True
                                break

                    if assigned_this_slot:
                        break

                if assigned_this_slot:
                    continue

                # If the failure is due to a "full shift" conflict (as the prompt describes),
                # attempt next-day resolution for any eligible employee who ranked this shift.
                if all_ranked_full:
                    # Try to move one employee to next day while preserving ranked preference.
                    movable: List[str] = []
                    for emp in employees:
                        if can_assign(emp, day, days_worked_count, worked_days):
                            if shift in preferences[emp][day]:
                                movable.append(emp)

                    rng.shuffle(movable)
                    for emp in movable:
                        resolved = resolve_next_day_ranked(emp, day_index, preferences[emp][day], schedule, days_worked_count, worked_days)
                        if resolved is not None:
                            assigned_this_slot = True
                            break

                    if assigned_this_slot:
                        continue

                # Final fallback: random eligible employee (may violate preference optimality, but preserves hard constraints).
                fallback = [e for e in employees if can_assign(e, day, days_worked_count, worked_days)]
                if not fallback:
                    print(
                        f"WARNING: Cannot reach minimum coverage for {day} {shift}. "
                        f"Assigned={len(schedule[day][shift])}, required={MIN_PER_SHIFT}."
                    )
                    break

                emp = rng.choice(fallback)
                if not try_assign(emp, day, shift, schedule, days_worked_count, worked_days):
                    # If we cannot assign even with fallback, it implies constraints/capacity prohibit progress.
                    break


def print_schedule(schedule: Schedule, title: str) -> None:
    """Print schedule in a screenshot-friendly format."""
    print(f"\n     {title}     \n")
    for day in DAYS:
        print(day)
        for shift in SHIFTS:
            assigned = schedule[day][shift]
            print(f"  {shift.title():<10}: {', '.join(assigned) if assigned else '(none)'}")
        print()


def main() -> None:
    """
    Scheduler entry point.

    Usage:
      python main.py [input.json]

    If no argument is provided, defaults to input.json in the current directory.
    """
    input_path = Path(sys.argv[1]) if len(sys.argv) >= 2 else Path("input.json")

    data = load_input(input_path)
    employees = data["employees"]
    preferences = data["preferences"]

    schedule = init_schedule()
    days_worked_count, worked_days = init_tracking(employees)

    # Deterministic randomness supports reproducible outputs for debugging and grading.
    rng = random.Random(42)

    # (bonus): coverage-first ranked assignment (fixes Sat/Sun starvation).
    assign_ranked_preferences_coverage_first(employees, preferences, schedule, days_worked_count, worked_days, rng)

    print("Scheduling complete (Python)")
    print(f"Configuration: MIN_PER_SHIFT={MIN_PER_SHIFT}, MAX_PER_SHIFT={MAX_PER_SHIFT}")
    print("Days worked per employee:")
    for emp in employees:
        print(f"  {emp}: {days_worked_count[emp]} days")

    print_schedule(schedule, "Final Weekly Schedule")


if __name__ == "__main__":
    main()

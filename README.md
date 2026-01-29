# Employee Shift Scheduler  
Advanced Programming Languages – Control Structures Assignment

---

## Overview
This project implements an employee scheduling application that demonstrates correct and effective use of **control structures** such as conditionals, loops, and branching across **two distinct programming languages: Python and Go**.

The application schedules employees across:
- **7 days per week**
- **3 shifts per day** (morning, afternoon, evening)

while enforcing real-world constraints such as maximum work limits, minimum staffing requirements, and conflict resolution.

Both implementations follow the same scheduling rules but are written independently to highlight differences in syntax, data structures, and control flow between an interpreted language (Python) and a compiled language (Go).

---

## Assignment Requirements Coverage

| Requirement | Status |
|------------|--------|
| Collect employee names | user can input information|
| Collect preferred shifts for each day | user can input preferred shifts|
| Store input in a structured format | user input stored in input.json file|
| One shift per employee per day | implemented in main.py and main.go|
| Maximum 5 working days per week | implemented in main.py and main.go |
| Minimum 2 employees per shift per day | implemented in main.py and main.go|
| Conflict detection and resolution | implemented in main.py and main.go |
| Weekly schedule output | implemented in main.py and main.go |
| Bonus: ranked shift preferences | implemented in main.py and main.go |
| Two sufficiently different languages | Python & Go |

---

## Project Structure

```
employee-scheduler/
│
├── python/
│   └── src/
│       ├── input_collector.py
│       └── main.py
│
├── go/
│   └── src/
│       ├── input_collector.go
│       └── main.go
│
├── input.json        # Generated at runtime
├── README.md
```

---

## How to Run the Program

### Python Version
```bash
cd python/src
python input_collector.py
python main.py input.json
```

### Go Version
```bash
cd go/src
go run input_collector.go
go run main.go input.json
```

---

## Command-Line Input Examples

### Example 1: Core Format (No Bonus)

```
Employee Schedule Input Collector
--------------------------------
How many employees? 1
Use ranked preferences (bonus)? (y/n): n

Employee 1 name: Arun
Enter shift preferences for Arun:
  Mon shift (morning/afternoon/evening): morning
  Tue shift (morning/afternoon/evening): afternoon
  Wed shift (morning/afternoon/evening): evening
  Thu shift (morning/afternoon/evening): morning
  Fri shift (morning/afternoon/evening): afternoon
  Sat shift (morning/afternoon/evening): morning
  Sun shift (morning/afternoon/evening): evening

Input collection complete.
Saved: input.json
```

In this mode, each employee provides **one preferred shift per day**.

---

### Example 2: Bonus Format (Ranked Preferences)

```
Employee Schedule Input Collector
--------------------------------
How many employees? 1
Use ranked preferences (bonus)? (y/n): y

Employee 1 name: Tripti
Enter shift preferences for Tripti:
  Mon ranked shifts (comma-separated): morning, evening, afternoon
  Tue ranked shifts (comma-separated): afternoon, morning, evening
  Wed ranked shifts (comma-separated): morning,afternoon,evening
  Thu ranked shifts (comma-separated): evening, afternoon,morning
  Fri ranked shifts (comma-separated): evening, morning, afternoon
  Sat ranked shifts (comma-separated): afternoon, evening, morning
  Sun ranked shifts (comma-separated): morning, evening, afternoon

Input collection complete.
Saved: input.json
```

In this mode, employees provide **priority-ordered shift preferences**, which the scheduler attempts to honor whenever constraints allow.

---

## Scheduling Logic Summary

The scheduler applies the following rules:

- An employee works **no more than one shift per day**
- An employee works **no more than five days per week**
- Each shift must have **at least two employees per day**
- If a preferred shift is full:
  - Other preferences are attempted on the same day
  - If unavailable, assignment is attempted on the **next day**
- A **coverage-first strategy** ensures weekends are staffed before weekly capacity is exhausted

Random selections (when required) use a fixed seed to ensure deterministic output.

---

## Output
The final weekly schedule is printed to the command prompt in a readable format:

```
Mon
  Morning   : Alice, Bob
  Afternoon : Charlie, Dana
  Evening   : Evan, Fiona
```

Screenshots of the output are included in the submission document as required.

---

## Assumptions
- A maximum shift capacity is defined to determine when a shift is considered *full*
- Input is validated during collection before scheduling begins
- Coverage and constraint correctness take priority over preference satisfaction when conflicts occur

All assumptions are documented and applied consistently in both implementations.

---

## Conclusion
This project fulfills all core requirements of the assignment and includes the optional bonus. It demonstrates structured control flow, constraint-driven logic, and comparative implementation across two different programming paradigms.

---
## License
Academic use only.
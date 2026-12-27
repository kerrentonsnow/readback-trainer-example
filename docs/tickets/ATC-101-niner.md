# ATC-101: "Runway niner" is marked wrong

**Type:** Bug  **Priority:** High  **Service:** unknown when reported

## Report
> In "Cleared for takeoff" I say exactly what the controller says, "runway niner", and it tells me I missed the runway. If I say "nine" it passes. Students are being taught the wrong habit.

## Steps to reproduce
1. Open "Cleared for takeoff".
2. Type: `runway niner, cleared for takeoff, Cessna 345AB`
3. Result: "Say again, 67%", with Runway missed. Expected: 100%.

## Acceptance criteria
- [ ] "niner" and "nine" are scored the same
- [ ] A test fails before the fix and passes after it
- [ ] No other test changes
- [ ] The changelog is updated

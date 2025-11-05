# Project Plan: Add Detection Mode Selection Menu

## Overview
Add an interactive menu at startup that allows users to explicitly choose between:
1. Subscription detection mode
2. Lead generation service detection mode

## Current Issue
- Tool detects both subscription and lead gen services simultaneously
- Users report it's checking for subscription-based sites when they want lead gen detection
- Need explicit mode selection to clarify what type of detection is being performed

## Proposed Changes

### 1. Add Detection Mode Selection Menu
**File**: `main.go`

**Changes**:
- Add a detection mode selection step before file selection
- Create a new `selectDetectionMode()` function that:
  - Shows menu with two options:
    - "1. Find Subscription-Based Services"
    - "2. Find Lead Generation Services"
  - Returns the selected mode (1 or 2)
  - Uses the same Bubble Tea UI pattern as file selection
- Pass the selected mode through to processing

### 2. Update Analysis Based on Mode
**File**: `main.go` in `processFile()` function

**Changes**:
- Accept a `detectionMode` parameter
- Based on mode:
  - Mode 1 (Subscription): Only output Subscription Status column and prices
  - Mode 2 (Lead Gen): Only output Lead Gen Status column and Business Type
- Update header row creation to match selected mode
- Update result row creation to match selected mode
- Update console output messages to reflect the selected mode

### 3. Update Analyzer to Support Focused Detection (Optional)
**File**: `analyzer.go`

**Note**: The analyzer can continue to detect both types. The filtering happens at the output level in main.go. No changes needed here unless we want to optimize performance by skipping certain checks.

## Output Format by Mode

### Mode 1: Subscription Detection
**Console Output**:
```
🔍 Mode: Subscription Detection
📋 Processing file: test.csv
...
  ✅ Subscription model detected
  💰 Prices found: $99/mo, $299/mo
```

**CSV Output**:
```
Domain, Subscription Status, Price 1, Price 2, ...
example.com, Yes, $99/mo, $299/mo, ...
```

### Mode 2: Lead Generation Detection
**Console Output**:
```
🔍 Mode: Lead Generation Service Detection
📋 Processing file: test.csv
...
  🎯 Lead Gen service detected
  🏢 Business Type: Lead Gen Service
```

**CSV Output**:
```
Domain, Lead Gen Status, Business Type
example.com, Yes, Lead Gen Service
```

## Tasks
- [ ] Create `selectDetectionMode()` function using Bubble Tea UI
- [ ] Update `main()` to call detection mode selection before file selection
- [ ] Add `detectionMode` parameter to `processFile()` function
- [ ] Update header row creation logic based on mode
- [ ] Update result row creation logic based on mode
- [ ] Update console output to show selected mode
- [ ] Update emoji/messaging to reflect selected mode
- [ ] Test Mode 1 with subscription sites
- [ ] Test Mode 2 with lead gen sites
- [ ] Build and release new version

## Testing Plan
1. Run tool, select Mode 1, verify only subscription columns in output
2. Run tool, select Mode 2, verify only lead gen columns in output
3. Test with command-line argument (should show mode selection)
4. Test both modes with headless browser fallback
5. Verify console output messages match selected mode

## Notes
- Keep UI consistent with existing file selection pattern
- Mode selection happens first, then file selection
- Both detection methods still run in analyzer (reuse existing code)
- Only the output columns differ based on mode
- Simplest approach: filter at output level, not at detection level

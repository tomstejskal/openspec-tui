# data-export Specification

## Purpose

Lets users take their data out of the product
in a portable format. <!-- a comment -->

## Requirements

### Requirement: CSV export
The system SHALL export data as CSV.

#### Scenario: Export
- **WHEN** the user exports
- **THEN** a CSV file is written

#### Scenario: Empty data
- **WHEN** there is no data
- **THEN** the CSV holds only the header

### Requirement: JSON export
The system SHALL export data as JSON.

#### Scenario: Export JSON
- **WHEN** the user picks JSON
- **THEN** a JSON file is written

```markdown
### Requirement: Inside a fence (not counted)
#### Scenario: Not counted
```

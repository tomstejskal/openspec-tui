# Spec Delta

## ADDED Requirements

### Requirement: XML export
The system SHALL export data as XML.

#### Scenario: Export XML
- **WHEN** the user picks XML
- **THEN** an XML file is written

### Requirement: YAML export
The system SHALL export data as YAML.

#### Scenario: Export YAML
- **WHEN** the user picks YAML
- **THEN** a YAML file is written

```
### Requirement: fenced, not counted
```

## MODIFIED Requirements

### Requirement: CSV export
The system SHALL export data as CSV with a BOM.

#### Scenario: Export
- **WHEN** the user exports
- **THEN** a CSV file with a BOM is written

## RENAMED Requirements

- FROM: `### Requirement: JSON export`
- TO: `### Requirement: JSON document export`

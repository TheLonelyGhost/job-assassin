## ADDED Requirements

### Requirement: Application carries optional JDAnalysis
The `Application` domain type SHALL include an optional `jd_analysis` field of type `JDAnalysis`. When absent, the field SHALL serialize as omitted (not null). Existing application JSON files on disk without this field SHALL deserialize successfully with `jd_analysis` set to nil.

#### Scenario: New application has no JDAnalysis
- **WHEN** a new application is created via POST /applications
- **THEN** the returned application has no `jd_analysis` field

#### Scenario: Existing file without jd_analysis loads cleanly
- **WHEN** the server starts and reads an application JSON file that has no `jd_analysis` key
- **THEN** the application loads without error with `jd_analysis` equal to nil

#### Scenario: JDAnalysis persisted as part of application file
- **WHEN** Hitman runs successfully for an application
- **THEN** the application's JSON file on disk contains the `jd_analysis` object

### Requirement: Application carries optional ResumeScore
The `Application` domain type SHALL include an optional `resume_score` field of type `ResumeScore`. When absent, the field SHALL serialize as omitted (not null). Existing application JSON files on disk without this field SHALL deserialize successfully with `resume_score` set to nil.

#### Scenario: New application has no ResumeScore
- **WHEN** a new application is created via POST /applications
- **THEN** the returned application has no `resume_score` field

#### Scenario: Existing file without resume_score loads cleanly
- **WHEN** the server starts and reads an application JSON file that has no `resume_score` key
- **THEN** the application loads without error with `resume_score` equal to nil

#### Scenario: ResumeScore persisted as part of application file
- **WHEN** Handler runs successfully for an application
- **THEN** the application's JSON file on disk contains the `resume_score` object

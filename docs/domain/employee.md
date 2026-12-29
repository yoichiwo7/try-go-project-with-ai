# Employee

An employee is a person who works, or worked, for the company. HR staff own the data.

## Data

| Field | Rule | Personal info |
| --- | --- | --- |
| Employee ID | HR assigns it. 1 to 20 characters from `A-Z`, `0-9`, and `-`. Unique and permanent. | No |
| Name | 1 to 100 characters. | Yes |
| Gender | Female, male, or other. | Yes |
| Age | 15 to 120. | Yes |
| Job title | 1 to 100 characters. | No |

Personal info is one unit: an employee has all three fields or none. The Go type, the
API message, and a database constraint all have this rule.

## Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Active: Hire
    Active --> Active: Update
    Active --> Offboarded: Offboard
    Offboarded --> Masked: Mask, after the retention period
    Active --> [*]: Delete
    Offboarded --> [*]: Delete
    Masked --> [*]: Delete
```

| Operation | Japanese term | Who | Effect |
| --- | --- | --- | --- |
| Hire | 入社 | HR | Creates an active employee. |
| Update | 変更 | HR | Replaces the personal info and the job title. |
| Offboard | 退社 | HR | Records that the employee left. The data becomes read-only. |
| Mask | マスキング | Batch job | Clears the personal info. The ID, job title, and dates stay for statistics. |
| Delete | 削除 | Administrator | Removes the record. |

- An operation takes effect at the time of the call. You cannot schedule one.
- Offboarding is final. A person who returns gets a new employee ID.
- The retention period is 90 days unless `MASK_RETENTION` sets another value.
- Masking cannot be undone.
- Delete is for cases outside the lifecycle, such as a mistaken registration. It needs
  a reason, which goes to the audit log. Do not write personal data in the reason.

## Audit

The audit log has one event for each hire, update, offboard, mask, and delete. The event
names the actor, the employee ID, and the result. An attempt that breaks a rule of the
lifecycle has an event too. A request with invalid fields does not.

A call that the group of the user does not allow also has an event. It names the actor
and the API method.

No event has the personal info of the employee.

## Known limits

- The stored age does not change with time. A date of birth would fix that. The
  requirements ask for the age.
- Backups and database logs keep personal info after masking. A production system needs
  a retention rule for them too.

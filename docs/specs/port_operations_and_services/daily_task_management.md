```mermaid
---
title: Daily Task Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    systemBoundary "Daily Task Management"
        view_tasks("View daily assigned tasks")
        view_calendar_tasks("View calendar tasks")
        export_calendar("Export calendar")
        update_tasks("Add task progress")
        update_status("Update task status")
        attach_images("Attach images")
        create_tasks("Create tasks")
        assign_tasks("Assign tasks")
        reassign_tasks("Reassign tasks")
        view_task_history("View task execution history")
        review_tasks("Review ongoing tasks")
        comment_progress("Comment task progress")
    end

    staff --- view_tasks
    staff --- view_calendar_tasks
    view_calendar_tasks ..> : extend export_calendar
    staff --- update_tasks
    update_tasks ..> : extend attach_images
    update_tasks ..> : extend update_status
    admin --- create_tasks
    admin --- assign_tasks
    assign_tasks ..> : extend reassign_tasks
    admin --- view_task_history
    admin --- review_tasks
    review_tasks ..> : extend comment_progress
```

| Use Case        | Assign tasks                                                   |
|-----------------|----------------------------------------------------------------|
| Actors          | Administrator                                                  |   
| Description     | The administrator assigns one or more tasks to the port staff. |
| Pre-conditions  | The port staff to assign to exists.                            |
| Post-conditions | The tasks are assigned.                                        |

| Actor action                                               | System response                                                          |
|------------------------------------------------------------|--------------------------------------------------------------------------|
| 1. The administrator searches the tasks to be assigned.    | 2. The system shows the matching tasks.                                  |
| 3. The administrator selects the tasks to be assigned.     |                                                                          |
| 4. The administrator selects tasks.                        |                                                                          |
| 5. The administrator searches the port staff to assign to. | 6. The system shows the matching port staff and their tasks information. |
| 7. The administrator selects the port staff to assign to.  |                                                                          |
| 8. The administrator submits the assignments.              | 7. The system updates the current assigned staff.                        |   
|                                                            | 8. The system saves the assignment change.                               |
|                                                            | 9. The system shows the updated tasks.                                   |

```mermaid
---
title: Assign Tasks Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Administrator
        start@{ shape: circle, label: " " }
        lookup_tasks[Look up tasks]
        select_tasks[Select assigning tasks]
        lookup_staffs[Look up staff]
        select_staffs[Select assigning staffs]
        confirm[Confirm assignments]
        review[Show updated tasks]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        tasks[:Task]
        search_tasks[Search tasks result]
        search_staffs[Search staffs result]
        assign_tasks[Update the tasks assignment]
        tasks_update[":Task\n[existing]"]
        record_assignment[Record the changes]
        tasks_log[":TaskLog\n[new]"]
    end
    
    start --> lookup_tasks
    lookup_tasks -->|Search query| search_tasks
    tasks -.-> search_staffs
    search_tasks -->|Show tasks result| select_tasks
    select_tasks --> lookup_staffs
    lookup_staffs -->|Search query| search_staffs
    search_staffs -->|Show staff results| select_staffs
    select_staffs --> confirm
    confirm -->|Submit details| assign_tasks
    assign_tasks -.-> tasks_update
    tasks_update ~~~ record_assignment
    assign_tasks --> record_assignment
    record_assignment -.-> tasks_log
    record_assignment -->|Updated task| review
    review --> done
    
```

```mermaid
---
title: Assign Tasks Sequence Diagram
---
sequenceDiagram
    actor admin as Administrator
    participant ui as :TaskUI
    participant control as :TaskControl
    participant task@{ "type" : "database" } as :Task
    participant user@{ "type" : "database" } as :User
    participant task_log@{ "type" : "database" } as :TaskLog
    
    admin ->> + ui: viewTasksList
    ui ->> + control: searchTasks
    control ->> + task: getTasks
    deactivate task
    control ->> - ui: TaskSummary[]
    ui ->> - admin: TaskList
    
    admin ->> + ui: selectTasks
    admin ->> ui: viewStaffList
    ui ->> + control: searchStaffs
    control ->> + user: getStaffs
    user ->> - control: Staff[]
    control ->> - ui: StaffSummaryWithTasks[]
    ui ->> - admin: StaffList

    admin ->> + ui: selectStaffs
    admin ->> ui: submitStaffSelection
    ui ->> + control: assignStaff
    control ->> + task: getTask
    task ->> + task_log: addTaskLog
    deactivate task_log
    deactivate task
    control ->> - ui: TaskDetail
    ui ->> - admin: showUpdatedTask
```

```mermaid
---
title: Task State Diagram
---
stateDiagram-v2
    [*] --> Pending
    Pending --> Ongoing
    Ongoing --> Completed
    Ongoing --> Incomplete
    Completed --> Ongoing
    Completed --> [*]
    Incomplete --> [*]
```
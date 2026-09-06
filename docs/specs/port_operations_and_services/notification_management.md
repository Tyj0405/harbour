```mermaid
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    systemBoundary "Notification Management"
        create_notification("Create operational notification")
        subscribe_notification("Subscribe notification")
        receive_notification("Receive current notification")
        dismiss_notification("Dismiss notification")
        view_notification_records("View past notification records")
    end
    
    admin --- create_notification
    admin --|> staff 
    staff --- subscribe_notification
    staff --- receive_notification
    staff --- dismiss_notification
    staff --- view_notification_records
```

| Use Case        | Create Operational Notification                                                            |
|-----------------|--------------------------------------------------------------------------------------------|
| Actors          | Administrator                                                                              |   
| Description     | The administrator creates and publishes an operational notification to all relevant staff. |
| Pre-conditions  | -                                                                                          |
| Post-conditions | The notification gets created.<br/>Notification is sent to staff based on roles.           |

| Actor action                                                                      | System response                                                    |
|-----------------------------------------------------------------------------------|--------------------------------------------------------------------|
| 1. The administrator creates a notification.                                      | 2. The system provides a form for filling notification details.    |
| 3. The administrator enters the notification details.                             |                                                                    |
| 4. The administrator chooses the relevant staff to receive, based on role policy. |                                                                    |
| 5. The administrator schedules the notification if needed.                        |                                                                    |
| 6. The administrator submits the notification details.                            | 7. The system creates the notification.                            |
|                                                                                   | 8. The system dispatches unread notifications to associated staff. |   

```mermaid
---
title: Create Operational Notification Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Administrator
        start@{ shape: circle, label: " " }
        enter_notification[Create notification details]
        view_role_policy[View roles]
        select_role[Select roles]
        need_schedule{Need scheduling?}
        schedule_notification[Set notification schedule]
        confirm[Confirm notification details]
    end

    subgraph System
        role[":Role"]
        get_role_policy[Get roles]
        create_notification[Create notification]
        notification[":Notification\n[new]"]
        dispatch_notification[Dispatch notification]
        notification_dispatch[":NotificationDispatch\n[new]"]
        done@{ shape: dbl-circ, label: " " }
    end
    
    start --> enter_notification
    enter_notification --> view_role_policy
    view_role_policy ~~~ role
    role -.-> get_role_policy
    view_role_policy -->|"Get available roles"| get_role_policy
    get_role_policy -->|"Show roles"| select_role
    select_role --> need_schedule
    need_schedule -->|"No"| confirm
    need_schedule -->|"Yes"| schedule_notification
    schedule_notification --> confirm
    confirm --> create_notification
    create_notification -.-> notification
    notification ~~~ dispatch_notification
    create_notification --> dispatch_notification
    dispatch_notification -.-> notification_dispatch
    notification_dispatch ~~~ done
    dispatch_notification --> done
```

```mermaid
---
title: Create Operational Notification Sequence Diagram
---
sequenceDiagram
    actor staff as Administrator
    participant ui as :NotificationUI
    participant control as :NotificationControl
    participant role@{ "type" : "database" } as :Role
    participant notification@{ "type" : "database" } as :Notification
    participant dispatch@{ "type" : "database" } as :NotificationDispatch
    
    staff ->> + ui: viewNewNotificationForm
    ui ->> + control: getAvailableRoles
    control ->> + role: getRoles
    deactivate role
    control ->> - ui: Role[]
    staff ->> ui: enterNotificationDetails
    staff ->> ui: selectRoles
    staff ->> ui: submitNotificationDetails
    ui ->> + control: makeNotification
    control ->> + notification: createNotification
    deactivate notification
    control ->> - ui: NotificationDetail
    ui ->> + control: dispatchNotification
    control ->> + dispatch: createNotificationDispatch
    deactivate dispatch
    control ->> - ui: NotificationDispatchSummary
    deactivate ui    
```
```mermaid
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    systemBoundary "Incident Report Management"
        submit_operational_incident_report("Submit operational incident report")
        view_incident("View active incident report")
        update_incident_status("Update incident status")
        upload_evidence("Upload supporting evidences images")
        review_incident_report("Review incident report")
        view_incident_history("View incident history")
        generate_report("Generate incident history report")
    end
    staff --- submit_operational_incident_report
    staff --- view_incident
    update_incident_status ..> : extend upload_evidence
    staff --- update_incident_status
    admin --- review_incident_report
    admin --- view_incident_history
    view_incident_history ..> : extend generate_report
```

| Use Case        | Update incident status                                                                |
|-----------------|---------------------------------------------------------------------------------------|
| Actors          | Port staff                                                                            |   
| Description     | The port staff updates an active incident to reflect its current progress and status. |
| Pre-conditions  | The incident record exists.                                                           |
| Post-conditions | The incident status is updated.<br/>The status record is logged.                      |

| Actor action                                                                  | System response                                                                          |
|-------------------------------------------------------------------------------|------------------------------------------------------------------------------------------|
| 1. The port staff collects incident information.                              |                                                                                          |
| 2. The port staff looks up the incident.                                      | 3. The system provides the incident information and status history.                      |
| 4. The port staff creates a new incident update.                              | 5. The system provides a editable area for selecting the current incident status.        |
| 6. The port staff selects the status and associated information such as port. |                                                                                          |
| 7. The port staff attaches images if needed.                                  | 8. The system receives the images and show preview.                                      |
| 9. The port staff adds remarks if needed.                                     |                                                                                          |   
| 10. The port staff submits the new status.                                    | 11. The system updates the incident status.                                              |
|                                                                               | 12. The system presents the updated incident information and status history to the user. |

```mermaid
---
title: Update Incident Status Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Port Staff
        start@{ shape: circle, label: " " }
        collect_info[Collect incident information]
        search_incident[Look up incident]
        select_status[Select new status]
        has_image{Has images?}
        attach_image[Attach images]
        has_remark{Has remarks?}
        add_remark[Add remarks]
        confirm[Confirm incident status update]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        incident[:Incident]
        show_incident[Show incident information]
        receive_image[Receive upload images]
        incident_status[":IncidentStatus\n[new]"]
        update_incident[Update incident status]
    end
    
    start --> collect_info
    collect_info --> search_incident
    search_incident -->|Search incident| show_incident
    search_incident ~~~ incident
    incident -.-> show_incident
    show_incident -->|Choose incident| select_status
    select_status --> has_image
    has_image -->|No| has_remark
    has_image -->|Yes| attach_image
    attach_image -->|upload images| receive_image
    receive_image -->|images saved| has_remark
    has_remark -->|No| confirm 
    has_remark -->|Yes| add_remark
    add_remark --> confirm
    confirm -->|Submit information| update_incident
    update_incident -.-> incident_status
    update_incident -->|Finish update| done
    
```

```mermaid
---
title: Update Incident Status Sequence Diagram
---
sequenceDiagram
    actor staff as Port Staff
    participant ui as :IncidentUI
    participant control as :IncidentControl
    participant incident@{ "type" : "database" } as :Incident
    participant status@{ "type" : "database" } as :IncidentStatus
    
    staff ->> + ui: viewIncidentList
    ui ->> + control: searchIncidents
    control ->> + incident: getIncidents
    deactivate incident
    control ->> + status: getIncidentStatus
    deactivate status
    control ->> - ui: IncidentSummary[]
    ui ->> - staff: IncidentList
    
    staff ->> + ui: selectIncident
    staff ->> ui: selectUpdatedStatus
    
    opt has images
        staff ->> ui: uploadImages
        ui ->> + control: saveImages
        control ->> - ui: File
        ui ->> staff: FileSaved
    end
   
    opt has remarks
        staff ->> ui: writeRemark
    end
    
    staff ->> ui: submitStatus
    ui ->> + control: addStatusUpdate
    control ->> + incident: getIncident
    incident ->> + status: addStatus
    deactivate status
    deactivate incident
    control ->> - ui: IncidentStatus
    ui ->> - staff: showUpdatedIncident
    
```

```mermaid
---
title: Incident State Diagram
---
stateDiagram-v2
    Not: Not Planned
    [*] --> Open
    Open --> Investigating
    Investigating --> Resolving
    Resolving --> Resolved
    Open --> Not
    Not --> [*]
    Resolved --> [*]
```

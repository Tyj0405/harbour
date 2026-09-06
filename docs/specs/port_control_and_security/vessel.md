```mermaid
---
title: Vessel Information Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    actor shipper("Shipper")
    systemBoundary "Vessel Information Management"
        create_vessel("Create vessel information")
        
        update_vessel("Update vessel information")
        
        remove_vessel("Remove vessel")
        
        create_port_entry("Create port entry request")
        register_vessel("Register vessels")
        
        review_request("Review port entry request")
        approve_request("Approve port entry request")
        reject_request("Reject port entry request")
        
        view_vessels("View registered vessels")        
    end
    
    shipper --- create_port_entry
    create_port_entry ..> : include register_vessel
    admin --- create_vessel
    admin --- update_vessel
    admin --- remove_vessel
    admin --- review_request
    review_request ..> : extend approve_request    
    review_request ..> : extend reject_request    
    admin --- view_vessels
```

| Use Case        | Review port entry request                                                                                            |
|-----------------|----------------------------------------------------------------------------------------------------------------------|
| Actors          | Administrator                                                                                                        |   
| Description     | The administrator can review a port entry request submitted by the shipping company and choose to approve or reject. |
| Pre-conditions  | The port entry request is made.                                                                                      |
| Post-conditions | -                                                                                                                    |

| Actor action                                         | System response                                 |
|------------------------------------------------------|-------------------------------------------------|
| 1. The administrator selects the entry request.      | 2. The system shows the entry request details.  |
| 3. The administrator chooses the new request status. | 4. The system updates the entry request status. |
|                                                      | 5. The system notifies the company.             |


```mermaid
---
title: Review Port Entry Request Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Port staff
        start@{ shape: circle, label: " " }
        select_request[Select port entry request]
        choose_status[Choose the new request status]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        request[:EntryRequest]
        get_request[Get entry request details]
        update_request[Set new status]
        to_request[":EntryRequest\n[existing]"]
        notify_company[Notify the company]
    end
    
    start --> select_request
    select_request --> get_request
    request -.-> get_request
    get_request -->|"Show request details"| choose_status
    choose_status -->|"Approve or reject"| update_request
    update_request -.-> to_request
    to_request ~~~ notify_company
    update_request --> notify_company
    notify_company -->|"Updated request"| done
```

```mermaid
---
title: Review Port Entry Request Sequence Diagram
---
sequenceDiagram
    actor a1 as Tenant user
    participant ui as :EntryRequestUI
    participant control as :EntryRequestControl
    participant control2 as :NotificationControl
    participant request@{ "type" : "database" } as :EntryRequest
    
    a1 ->> + ui: viewRequest
    ui ->> + control: getRequestDetails
    control ->> + request: getRequest
    deactivate request
    deactivate control
    
    alt "Approve request"
    
        a1 ->> ui: approveRequest
        ui ->> + control: setApproveStatus
        control ->> + request: updateStatus
        deactivate request
        
        control --) + control2: sendNotification
        deactivate control2
        deactivate control
    else "Reject request
    
        a1 ->> ui: rejectRequest
        ui ->> + control: setRejectStatus 
        control ->> + request: updateStatus
        deactivate request
        deactivate control
    end
    
    deactivate ui
```
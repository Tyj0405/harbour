```mermaid
---
title: Cargo Operation Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    actor shipper("Shipper")
    systemBoundary "Cargo Operation Management"
        register_shipping_request("Register shipping request")
        register_cargo("Register cargo")
        update_cargo_info("Update cargo information")
        view_historical_cargo("View historical cargo records")
        review_cargo("Review cargo records")
        update_cargo_status("Update cargo status")
        update_cargo_movement("Update cargo movement")
        upload_cargo_images("Upload cargo evidence images")
        view_cargo_info("View registered cargo")
        view_company_info("View company info")
        view_vessel_info("View vessel info")
        view_container_info("View container info")
    end
    
    shipper --- register_shipping_request
    register_shipping_request ..> : include register_cargo
    shipper --- update_cargo_info
    admin --|> shipper
    admin --- view_historical_cargo
    admin --- review_cargo
    staff --- view_cargo_info
    view_cargo_info ..> : extend view_company_info
    view_cargo_info ..> : extend view_vessel_info
    view_cargo_info ..> : extend view_container_info
    staff --- update_cargo_status
    update_cargo_status ..> : extend update_cargo_movement
    update_cargo_status ..> : extend upload_cargo_images
```

| Use Case        | Update Cargo Status                                                                                                 |
|-----------------|---------------------------------------------------------------------------------------------------------------------|
| Actors          | Port staff                                                                                                          |   
| Description     | The port staff send a cargo status update based on the operational event happening such as unloading and onloading. |
| Pre-conditions  | Cargo is registered in the system.                                                                                  |
| Post-conditions | The cargo status is updated<br/>The status record is logged.                                                        |

| Actor action                                                                   | System response                                                                      |
|--------------------------------------------------------------------------------|--------------------------------------------------------------------------------------|
| 1. The port staff collects cargo operation information                         |                                                                                      |
| 2. The port staff looks up the registered cargo                                | 3. The system provides the cargo information and status history                      |
| 4. The port staff creates a new cargo update                                   | 5. The system provides a editable area for selecting the current cargo status        |
| 6. The port staff selects the status and associated information such as vessel |                                                                                      |
| 7. The port staff attaches images if needed                                    | 8. The system receives the images and show preview                                   |
| 9. The port staff adds remarks if needed                                       |                                                                                      |   
| 10. The port staff submits the new status                                      | 11. The system updates the cargo status                                              |
|                                                                                | 12. The system presents the updated cargo information and status history to the user |

```mermaid
---
title: Update Cargo Status Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Port Staff
        start@{ shape: circle, label: " " }
        collect_info[Collect operation information]
        search_cargo[Look up registered cargo]
        select_status[Select new status]
        has_image{Has images?}
        attach_image[Attach images]
        has_remark{Has remarks?}
        add_remark[Add remarks]
        confirm[Confirm cargo status update]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        cargo[:Cargo]
        show_cargo[Show cargo information]
        receive_image[Receive upload images]
        cargo_status[":CargoStatus\n[new]"]
        update_cargo[Update cargo status]
    end
    
    start --> collect_info
    collect_info --> search_cargo
    search_cargo -->|Search cargo| show_cargo
    search_cargo ~~~ cargo
    cargo -.-> show_cargo
    show_cargo -->|Choose cargo| select_status
    select_status --> has_image
    has_image -->|No| has_remark
    has_image -->|Yes| attach_image
    attach_image -->|upload images| receive_image
    receive_image -->|images saved| has_remark
    has_remark -->|No| confirm 
    has_remark -->|Yes| add_remark
    add_remark --> confirm
    confirm -->|Submit information| update_cargo
    update_cargo -.-> cargo_status
    update_cargo -->|Finish update| done
```

```mermaid
---
title: Update Cargo Status Sequence Diagram
---
sequenceDiagram
    actor staff as Port Staff
    participant ui as :CargoUI
    participant control as :CargoControl
    participant cargo@{ "type" : "database" } as :Cargo
    participant status@{ "type" : "database" } as :CargoStatus
    
    staff ->> + ui: viewCargoList
    ui ->> + control: searchCargos
    control ->> + cargo: getCargos
    deactivate cargo
    control ->> + status: getCargoStatus
    deactivate status
    control ->> - ui: CargoSummary[]
    ui ->> - staff: CargoList
    
    staff ->> + ui: selectCargo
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
    control ->> + cargo: getCargo
    cargo ->> + status: addStatus
    deactivate status
    deactivate cargo
    control ->> - ui: CargoStatus
    ui ->> - staff: showUpdatedCargo
```

```mermaid
---
title: Cargo State Diagram
---
stateDiagram-v2
    [*] --> Shipping
    Shipping --> Unloading
    Unloading --> Storage
    Storage --> Onloading
    Onloading --> Shipping
    Shipping --> [*]
```
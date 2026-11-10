```mermaid
---
title: Port Trafficking Management Use Case Diagram
---
usecase-beta
    direction LR
    actor staff("Port Staff")
    systemBoundary "Port Trafficking Management"
        update_vessel_status("Update vessel status")

        update_vessel_location("Update vessel location")

        allocate_vessel("Allocate vessels location")

        view_location("View vessel and staff location")
    end
    
    staff --- update_vessel_status
    staff --- update_vessel_location
    staff --- allocate_vessel
    staff --- view_location
```

| Use Case        | Allocate vessel location                                                                                                                             |
|-----------------|------------------------------------------------------------------------------------------------------------------------------------------------------|
| Actors          | Port staff                                                                                                                                           |   
| Description     | Port staff can allocate specific port infrastructure resources to associate the usage state of the infrastructure, such as anchoring at a anchorage. |
| Pre-conditions  | The vessel record exists in the system.<br/>The infrastructure exists in the system.                                                                 |
| Post-conditions | The allocation is saved.                                                                                                                             |

| Actor action                                                     | System response                                           |
|------------------------------------------------------------------|-----------------------------------------------------------|
| 1. The port staff select the vessel.                             | 2. The system returns the vessel details.                 |
| 3. The port staff fetch the list of infrastructure.              | 4. The system returns the available infrastructures.      |
| 5. The port staff choose an infrastructure space for the vessel. | 6. The system checks if the infrastructure has space.     |
|                                                                  | 7. The system updates the vessel infrastructure location. |

```mermaid
---
title: Allocate Vessel Location Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Port staff
        start@{ shape: circle, label: " " }
        select_vessel[Select vessel]
        fetch_infra[Fetch newest available infrastructure]
        select_infra[Choose infrastructure]
        show_invalid_capacity[Show invalid capacity]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        vessel[:Vessel]
        get_vessel[Get vessel details]
        infra[:PortInfrastructure]
        get_infra[Get available infrastructure]
        check_has_capacity[Check has capacity]
        has_capacity{Has capacity?}
        update_allocation[Update vessel allocation] 
    end
    
    start --> select_vessel
    select_vessel --> get_vessel
    select_vessel ~~~ vessel
    vessel -.-> get_vessel
    
    get_vessel --> fetch_infra
    fetch_infra --> get_infra
    fetch_infra ~~~ infra
    
    infra -.-> get_infra
    get_infra --> select_infra
    select_infra --> check_has_capacity
    check_has_capacity --> has_capacity
    
    has_capacity -->|"No"| show_invalid_capacity
    show_invalid_capacity --> done
    
    has_capacity -->|"Yes"| update_allocation
    update_allocation --> done
```

```mermaid
---
title: Allocate Vessel Location Sequence Diagram
---
sequenceDiagram
    actor a1 as Port Staff
    participant ui as :UI
    participant control as :Control
    participant vessel@{ "type" : "database" } as :Vessel
    participant infra@{ "type" : "database" } as :PortInfrastructure
    
    a1 ->> + ui: viewVessel
    ui ->> + control: getVesselDetails
    control ->> + vessel: getVessel
    deactivate vessel
    control ->> - ui: VesselDetails
    
    a1 ->> ui: fetchAvailableInfrastructure
    ui ->> + control: getAvailableInfrastructures
    control ->> + vessel: getInfrastructure
    deactivate vessel
    control ->> + control: filterUnavailable
    deactivate control
    control ->> - ui: InfrastructureSummary[]
    
    a1 ->> ui: chooseInfrastructureSpace
    ui ->> + control: allocateInfrastructureSpace
    control ->> + control: checkHasSpace
    deactivate control
    
    alt "If has space"
        control ->> + vessel: updateVessel
        deactivate vessel
        control ->> ui: UpdatedVessel
    else "If no space"
        control ->> - ui: InsufficientSpace
    end
    
    deactivate ui
```

```mermaid
---
title: Shipping Vessel Docking State
---
stateDiagram-v2
    [*] --> Underway
    Underway --> Docking
    Docking --> Anchored
    Anchored --> Docking
    Docking --> Moored
    Moored --> Underway
    Underway --> [*]
```
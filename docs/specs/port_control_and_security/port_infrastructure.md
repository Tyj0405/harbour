```mermaid
---
title: Port Infrastructure Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    systemBoundary "Port Infrastructure Management"
        create_infra("Create port infrastructure")
        
        update_infra("Update port infrastructure information")
        
        remove_infra("Remove port infrastructure")
        
        set_limit("Set infrastructure usage limit")

        map_infra("Map port infrastructure location")

        view_infra_map("View infrastructure map")
        view_usage("View infrastructure usage")
    end

    admin --- create_infra
    admin --- update_infra
    admin --- remove_infra
    admin --- set_limit
    admin --- map_infra
    admin --- view_infra_map
    view_infra_map ..> : include view_usage
```

| Use Case        | Set infrastructure usage limit                                                                    |
|-----------------|---------------------------------------------------------------------------------------------------|
| Actors          | Administrator                                                                                     |   
| Description     | The administrator can set resource limits on infrastructures such as max vessels in an anchorage. |
| Pre-conditions  | The infrastructure is in the system.                                                              |
| Post-conditions | The infrastructure limit is updated.                                                              |

| Actor action                                             | System response                                                                               |
|----------------------------------------------------------|-----------------------------------------------------------------------------------------------|
| 1. The administrator selects the infrastructure to edit. | 2. The system returns the infrastructure information, with related resources listed editable. |
| 3. The administrator chooses the resource to edit.       | 4. The system returns the resource usage and current limit.                                   |
| 5. The administrator set the new limit.                  | 6. The system checks the limit is above the current usage                                     |
|                                                          | 7. The system sets the new limit.                                                             |  
|                                                          | 8. The system returns the new updated limit with the current resources usage.                 |

```mermaid
---
title: Set Infrastructure Usage Limit Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph Administrator
        start@{ shape: circle, label: " " }
        select_infra[Select infrastructure]
        choose_resource[Choose resource]
        show_bad_limit[Show limit exceed usages]
        done1@{ shape: dbl-circ, label: " " }
        set_limit[Set new limit]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        infra[:PortInfrastructure]
        get_infra_details[Get infrastructure details]
        infra2[:PortInfrastructure]
        get_resource_details[Get resource details]
        check_limit[Check the new limit]
        above_usage{Above current usage}
        update_limit[Update limit]
        get_updated_resource[Get updated resource]
        infra3[":PortInfrastructure\n[existing]"]
    end
    
    start --> select_infra
    select_infra -->|"Infrastructure"| get_infra_details
    select_infra ~~~ infra
    infra -.-> get_infra_details
    
    get_infra_details -->|"Infra details"| choose_resource
    choose_resource -->|"Resource"| get_resource_details
    choose_resource ~~~ infra2
    infra2 -.-> get_resource_details
    
    get_resource_details -->|"Resource details"| set_limit
    set_limit -->|"New limit"| check_limit 
    check_limit --> above_usage
    above_usage -->|"Yes"| show_bad_limit
    show_bad_limit --> done1

    above_usage -->|"No"| update_limit
    update_limit -.-> infra3
    infra3 ~~~ get_updated_resource
    update_limit --> get_updated_resource
    get_updated_resource --> done
```

```mermaid
---
title: Set Infrastructure Usage Limit Sequence Diagram
---
sequenceDiagram
    actor a1 as Administrator
    participant ui as :InfrastructureUI
    participant control as :InfrastructureControl
    participant infra@{ "type" : "database" } as :PortInfrastructure
    
    a1 ->> + ui: selectInfrastructure
    ui ->> + control: getInfrastructureDetails
    control ->> + infra: getInfrastructure
    deactivate infra
    deactivate control
    ui ->> - a1: InfrastructureDetails
    
    a1 ->> + ui: selectResource
    ui ->> + control: getInfrastructureResouce
    control ->> + infra: getInfrastructure
    deactivate infra
    deactivate control
    ui ->> a1: ResourceDetails
    
    a1 ->> ui: setNewLimit
    ui ->> + control: checkLimitAboveCurrentUsage
    control ->> + infra: getInfrastructureUsage
    deactivate infra
    
    alt "If new limit is below usage"
        control ->> + infra: updateInfrastructure
        deactivate infra
        control ->> ui: InfrastructureResource 
        ui ->> a1: showUpdatedLimit
    else "If new limit is above usage"
        control ->> - ui: ResourceUsage
        ui ->> a1: showCurrentUsageLimit
    end
    
    deactivate ui
```
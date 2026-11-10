```mermaid
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    systemBoundary "Operational Dashboard Management"
        view_daily_activity("View daily operational activities")
        customize_dashboard("Customize dashboard layout")
        add_component("Add component")
        remove_component("Remove component")
        reorder_component("Reorder component")
        configure_dashboard_components("Configure dashboard components")
        view_operational_statistics("View operational statistics") 
        generate_daily_reports("Generate daily reports")
        create_default_dashboard("Create shared dashboard layout")
        review_historical_information("Review historical operation information")
        generate_historical_reports("Generate historical reports")
    end
    
    staff --- view_daily_activity
    staff --- customize_dashboard
    customize_dashboard ..> : extend add_component
    customize_dashboard ..> : extend remove_component
    customize_dashboard ..> : extend reorder_component
    customize_dashboard ..> : extend configure_dashboard_components
    admin --|> staff
    admin --- view_operational_statistics
    view_operational_statistics ..> : extend generate_daily_reports
    admin --- create_default_dashboard
    admin --- review_historical_information
    review_historical_information ..> : extend generate_historical_reports
```

| Use Case        | Customize Dashboard Layout                                                                                                                          |
|-----------------|-----------------------------------------------------------------------------------------------------------------------------------------------------|
| Actors          | User                                                                                                                                                |   
| Description     | The user can customize their dashboard layout with prebuilt or custom components and reorder the components to fit their preferences with previews. |
| Pre-conditions  | The dashboard components are available.                                                                                                             |
| Post-conditions | The user dashboard is updated.                                                                                                                      |

| Actor action                                               | System response                                                        |
|------------------------------------------------------------|------------------------------------------------------------------------|
| 1. The user chooses to edit the dashboard.                 | 2. The system turns the dashboard into an editable drag and drop area. |
| 4. The user selects components to add.                     | 3. The system loads all the available components.                      |
| 5. The user configures the component with options.         |                                                                        |
| 6. The user submits the component to add.                  | 7. The system adds the component to the user dashboard.                |
| 8. The user selects components to delete.                  | 9. The system removes the components from the user dashboard.          |
| 10. The user is shown a preview for the updated dashboard. |                                                                        |   
| 11a. The user saves changes.                               | 12. The system updates the user dashboard with the applied changes.    |
| 11b. The user rolls back and discards the changes.         |                                                                        |

```mermaid
---
title: Customize Dashboard Layout Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph User
        start@{ shape: circle, label: " " }
        edit["Edit dashboard"]
        make_component_changes["Make layout changes"]
        finish{"Finish?"}
        save_or_discard{"Save?"}
        save["Save changes"]
        discard["Discard and rollback changes"]
        done2@{ shape: dbl-circ, label: " " }
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        dashboard[":Dashboard"]
        load_dashboard["Load dashboard"]
        dashboard_existing[":Dashboard\n[existing]"]
        update_dashboard["Update dashboard"]
    end
    
    start --> edit
    edit -->|"View dashboard"| load_dashboard
    edit ~~~ dashboard
    dashboard -.-> load_dashboard
    load_dashboard -->|"Edit dashboard"| make_component_changes
    make_component_changes --> finish
    finish -->|"No"| make_component_changes
    finish -->|"Yes"| save_or_discard
    save_or_discard -->|"Save"| save
    save -->|"Submit changes"| update_dashboard
    update_dashboard -.-> dashboard_existing
    update_dashboard -->|"Finish saving"| done
    save_or_discard -->|"Discard"| discard
    discard --> done2
```

```mermaid
---
title: Customize Dashboard Layout Sequence Diagram
---
sequenceDiagram
    actor user as User
    participant ui as :DashboardUI
    participant control as :DashboardControl
    participant dashboard@{ "type" : "database" } as :Dashboard
    
    user ->> + ui: viewDashboard
    ui ->> + control: loadDashboard
    control ->> + dashboard: getDashboard
    deactivate dashboard
    control ->> - ui: DashboardLayout
    
    loop Has changes
        user ->> ui: makeLayoutChanges
    end
    
    alt Save changes
        user ->> ui: saveChanges
        ui ->> + control: uploadDashboardChanges
        control ->> + dashboard: updateDashboard
        deactivate dashboard
        control ->> - ui: UpdatedDashboardLayout
    else Discard changes
        user ->> ui: disardChanges
    end
    
    deactivate ui
```
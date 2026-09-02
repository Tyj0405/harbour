```mermaid
usecase-beta
    direction LR
    actor admin("Administrator")
    actor staff("Port Staff")
    actor shipper("Shipper")
    systemBoundary "Port Operations and Services System"
        cargo_operation_management("Cargo Operation Management")
        daily_task_management("Daily Task Management")
        incident_report("Incident Report Management")
        notification_management("Notification Management")
        operational_dashboard("Operational Dashboard Management")
    end
    
    shipper -- cargo_operation_management
    admin --- cargo_operation_management
    staff --- cargo_operation_management
    admin --- daily_task_management
    staff --- daily_task_management
    admin --- incident_report
    staff --- incident_report
    admin --- notification_management
    staff --- notification_management
    admin --- operational_dashboard
    staff --- operational_dashboard
```

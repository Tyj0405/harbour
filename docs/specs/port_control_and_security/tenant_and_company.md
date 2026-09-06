```mermaid
---
title: Tenant and Company Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    actor shipper("Shipper")
    systemBoundary "Tenant and Company Management"
        register_tenant("Register tenant account")
        
        create_company("Create company profile")
        set_address("Set company address")
        attach_image("Attach company image")
        
        update_company("Update company profile")
        
        remove_company("Remove company profile")
        
        create_company_link("Create company access link")
        set_link_expiry("Set access expiry")
        
        access_company_system("Access company portal")
        
        request_termination("Request tenant account termination")
    end

    admin --- register_tenant
    admin --- create_company
    create_company ..> : extend set_address
    create_company ..> : extend attach_image
    admin --- update_company
    admin --- remove_company
    admin --- create_company_link
    create_company_link ..> : extend set_link_expiry
    admin --- request_termination
    shipper -- access_company_system
```

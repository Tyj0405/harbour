```mermaid
---
title: User Access Control Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    systemBoundary "User Access Control Management"
        create_role("Create roles")
        
        update_role("Update roles")
        add_resource_policy("Add resource policies")
        remove_resource_policy("Remove resource policies")
        
        remove_role("Remove roles")
        
        assign_role("Assign tenant roles")
        
        deassign_role("Deassign tenant roles")
        
        view_roles_and_policies("View roles and policies")
    end

    admin --- create_role
    admin --- update_role
    update_role ..> : extend add_resource_policy
    update_role ..> : extend remove_resource_policy
    admin --- remove_role
    admin --- assign_role
    admin --- deassign_role
    admin --- view_roles_and_policies
```


| Use Case        | Authorize resource access                                                                               |
|-----------------|---------------------------------------------------------------------------------------------------------|
| Actors          | User                                                                                                    |   
| Description     | The user access are checked before action on protected resources based on the configured role policies. |
| Pre-conditions  | The user is authenticated.                                                                              |
| Post-conditions | The action is authorized or not based on the policy.                                                    |

| Actor action                                                          | System response                                                                       |
|-----------------------------------------------------------------------|---------------------------------------------------------------------------------------|
| 1. The user performs an action on a protected resource in the system. | 2. The system intercepts the current action.                                          |
|                                                                       | 3. The system get the related authenticated user.                                     |
|                                                                       | 4. The system get the roles and policies assigned to the user.                        |
|                                                                       | 5. The system process the policies and use the actions based on the current resource. |
|                                                                       | 6. The system continues the current action if not denied.                             |


```mermaid
---
title: Authorize Resource Access Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph User
        start@{ shape: circle, label: " " }
        perform_action[Perform action on protected resource]
    end
    
    subgraph System
        intercept[Intercept action]
        user[:User]
        get_user[Get authentication user]
        role[:Role]
        get_roles[Get assigned roles]
        policy[:RolePolicy]
        get_policies[Get role policies]
        process_policy[Process policies]
        is_denied{Is access denied}
        done1@{ shape: dbl-circ, label: " " }
        continue[Continue system action]
        done@{ shape: dbl-circ, label: " " }
    end
    
    start --> perform_action
    perform_action --> intercept
    perform_action ~~~ user
    
    intercept --> get_user
    intercept ~~~ user
    
    user -.-> get_user
    get_user --> get_roles
    get_user ~~~ role
    
    role -.-> get_roles
    get_roles --> get_policies
    get_roles ~~~ policy
    
    policy -.-> get_policies
    get_policies --> process_policy
    process_policy --> is_denied
    
    is_denied -->|"Yes"| done1
    done1 ~~~ continue
    is_denied -->|"No"| continue
    continue --> done
```

```mermaid
---
title: Authorize Resource Access Sequence Diagram
---
sequenceDiagram
    actor a1 as User
    participant system as :System
    participant control as :AuthControl
    participant user@{ "type" : "database" } as :User
    participant role@{ "type" : "database" } as :Role
    participant policy@{ "type" : "database" } as :RolePolicy
    
    a1 ->> + system: doStuff
    system ->> + control:verifyAccess
    control ->> + user: getUser
    deactivate user
    control ->> + role: getRole
    deactivate role
    control ->> + policy: getPolicy
    deactivate policy
    
    alt "Access is denied
        control ->> system: AccessAllowed
    else
        control ->> - system: AccessDenied
    end
    
    deactivate system
```
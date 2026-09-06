```mermaid
---
title: User Access Management Use Case Diagram
---
usecase-beta
    direction LR
    actor admin("Administrator")
    actor tenant("Port Staff")
    systemBoundary "User Access Management"
        create_user("Create tenant user")
        
        update_user("Update tenant user")
        
        remove_user("Remove tenant user")
        
        reset_user_password("Reset tenant user password")
        
        sign_in("Sign in")
        log_sign_in("Log sign in event")
        multifactor_auth("Multifactor sign in")
        throttle("Throttle sign in attempt")
        
        logout("Logout")
        log_logout("Log logout event")
        
        add_sign_in("Add sign in methods")
        
        remove_sign_in("Remove sign in methods")
    end

    admin --|> tenant
    admin --- create_user
    admin --- update_user
    admin --- remove_user
    admin --- reset_user_password
    tenant --- sign_in
    sign_in ..> : include log_sign_in
    sign_in ..> : extend multifactor_auth
    sign_in ..> : extend throttle
    tenant --- logout
    logout ..> : include log_logout
    tenant --- add_sign_in
    tenant --- remove_sign_in
```

```mermaid
---
title: Login Userflow
---
flowchart TD
    start([Start]) --> id1["Open tenant login screen"]
    id1 --> id2["Choose login method
    - username, and password
    - email and password"]
    id2 --> id3["Submit information"]
    id3 --> id4["Login"]
    id4 --> id5{Credentials valid?}
    id5 -->|No| id6["Failed to login"]
    id6 --> end1
    id5 -->|Yes| id7{Require two factor?}
    id7 -->|No| id8["Successful login"]
    id8 --> end1
    id7 -->|Yes| id9["List configured / available two factor methods
    - Email OTP
    - SMS OTP
    - Authenticator app TOTP
    - Backup codes"] 
    id9 --> id10["Choose method"]
    id10 --> id11["Submit two factor code"]
    id11 --> id12{Two factor code valid?}
    id12 -->|No| id9
    id12 -->|Yes| id8
    
    end1([End])
```


| Use Case        | Sign in                                                                            |
|-----------------|------------------------------------------------------------------------------------|
| Actors          | System user                                                                        |   
| Description     | System user can login into the system using their configured credentials settings. |
| Pre-conditions  | -                                                                                  |
| Post-conditions | The user is logged in.                                                             |

| Actor action                                                  | System response                                      |
|---------------------------------------------------------------|------------------------------------------------------|
| 1. The system user enters the tenant id.                      | 2. The system returns the tenant login if it exists. |
| 3. The system user submits the login information.             | 4. The system checks the login credentials.          |
|                                                               | 5. The system returns the login result.              |
| 6. The system user chooses the available multifactor methods. |                                                      |
| 7. The system user submits the login code.                    | 8. The system checks the login code.                 |   
|                                                               | 9. The system returns the result.                    |   
| 10. The system user logins.                                   |                                                      |

Alternative flow: 
A1: Step 5 → Step 6 if credentials valid and has 2fa.
A2: Step 5 → Step 10 if credentials valid and does not have 2fa.


```mermaid
---
title: Sign in Activity Diagram
config:
  theme: redux
  look: neo
---
swimlane-beta TD
    subgraph User
        start@{ shape: circle, label: " " }
        enter_tenant[Enter tenant id]
        enter_login[Enter login information]
        enter_code[Enter 2FA code]
        done@{ shape: dbl-circ, label: " " }
    end
    
    subgraph System
        tenant[:Tenant]
        get_tenant[Get tenant]
        has_tenant{Has tenant}
        done1@{ shape: dbl-circ, label: " " }
        user[:User]
        check_credentials[Check login credentials]
        is_login_valid{Is valid}
        done2@{ shape: dbl-circ, label: " " }
        has_2fa{Has 2FA}
        done2@{ shape: dbl-circ, label: " " }
        generate_code[Generate code]
        new_code[":TemporaryOneTimeCode\n[new]"]
        code[:TemporaryOneTimeCode]
        check_code[Check login code]
        is_2fa_valid{Is valid} 
        done3@{ shape: dbl-circ, label: " " }
        sign_in[Sign in user]
        store_sign_in[Store sign in event]
        event[":SecurityEvent\n[new]"]
    end
    
    start --> enter_tenant
    enter_tenant -->|"Get tenant login"| get_tenant
    tenant -.-> get_tenant
    get_tenant --> has_tenant
    has_tenant -->|"No"| done1
    has_tenant -->|"Yes"| enter_login
    enter_login -->|"Submit credentials"| check_credentials
    user -.-> check_credentials
    check_credentials --> is_login_valid
    is_login_valid -->|"No"| done2
    is_login_valid -->|"Yes"| has_2fa
    has_2fa -->|"No"| sign_in
    has_2fa -->|"Yes"| generate_code
    generate_code -.-> new_code
    new_code ~~~ code
    generate_code -->|"Show two factor needed"| enter_code
    generate_code ~~~ code
    enter_code -->|"Submit code"| check_code
    code -.-> check_code 
    check_code --> is_2fa_valid
    is_2fa_valid -->|"No"| done3
    is_2fa_valid -->|"Yes"| sign_in
    sign_in --> store_sign_in
    store_sign_in -.-> event
    store_sign_in --> done
```

```mermaid
---
title: Sign in Sequence Diagram
---
sequenceDiagram
    actor user as System user
    participant ui as :SignInUI
    participant control as :SignInControl
    participant tenant@{ "type" : "database" } as :Tenant
    participant user_login@{ "type" : "database" } as :User
    participant code@{ "type" : "database" } as :TemporaryOneTimeCode
    participant event@{ "type" : "database" } as :SecurityEvent
    
    user ->> + ui: getTenantLogin
    ui ->> + control: getTenantInfo
    control ->> + tenant: getTenant
    deactivate tenant
    deactivate control
    ui ->> - user: TenantLogin
    
    opt If tenant exists
        user ->> + ui: signIn
        user ->> ui: submitLoginInfo
        ui ->> + control: checkCredentials
        control ->> + user_login: getUserCredentials
        deactivate user_login
        
        alt "If credentials is valid"
            opt "If has 2FA"
                control ->> + code: generateCode
                deactivate code
                control ->> ui: AvailableTwoFactorMethod[]
                alt "If code is valid"
                    control ->> + event: createLoginEvent
                    deactivate event
                else "If code is invalid
                    ui ->> user: exitLogin
                end               
            end
            
            control ->> + event: createLoginEvent
            deactivate event
            control ->> - ui: LoginDetails
        else "If credentials is invalid"
            ui ->> user: exitLogin
        end
        deactivate ui
    end
```

```mermaid
---
title: Sign in State Diagram
---
stateDiagram-v2
    [*] --> Unauthenticated
    Unauthenticated --> Checking
    Checking --> Authenticated
    Checking --> Multifactor
    Multifactor --> Authenticated
    Authenticated --> [*]
```
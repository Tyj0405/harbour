```mermaid
---
title: Multifactor Auth
---
stateDiagram-v2
    [*] --> Unauthenticated
    Unauthenticated --> Checking
    Checking --> Authenticated
    Checking --> Multifactor
    Multifactor --> Authenticated
    Authenticated --> [*]
```

```mermaid
---
title: Multifactor Login
---
sequenceDiagram
    participant User
    participant Auth@{"alias": "Auth Service"}
    User->>+Auth: Login
    Auth->>Auth: Check credentials
    Auth->>Auth: Check 2FA required
    Auth->>-User: Require 2FA
    
    User->>+Auth: Send 2FA
    Auth->>Auth: Check 2FA credentials
    Auth->>-User: Authenticate user
```

```mermaid
---
title: Login Userflow
---
flowchart TD
    start([Start]) --> id1["Open login screen"]
    id1 --> id2["Choose login method
    - Tenant, username, and password
    - Email and password"]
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
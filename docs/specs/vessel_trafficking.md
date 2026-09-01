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
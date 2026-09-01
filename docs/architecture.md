[//]: # (https://mermaid.ai/open-source/syntax/flowchart.html)

```mermaid
---
title: Overall System Architecture 
---
graph TB
    Mobile["Android Client"]
    Desktop["Desktop Client"]
    Backend["Go Server"]
    Database[("PostgreSQL DB")]
    Redis[("Redis")]

    Mobile ---|gRPC Requests| Backend
    Desktop ---|gRPC Requests| Backend
    Backend ---|Read/Write| Database
    Backend ---|Read/Write Sessions| Redis
    
    style Mobile fill:#607D8B
    style Desktop fill:#4CAF50
    style Backend fill:#9C27B0
    style Database fill:#2196F3
    style Redis fill:#FF9800
```

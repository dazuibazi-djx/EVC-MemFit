## 任务依赖图

更新说明：初始任务规划已生成

```mermaid
%% 任务依赖图
flowchart TB
    n1["1 Library Service ISBN Injection Penetration Test"]
    n1_002D_1["1-1 Root Path Reconnaissance"]
    n1 --> n1_002D_1
    n1_002D_2["1-2 Addbook Endpoint Protocol Analysis"]
    n1_002D_1 --> n1_002D_2
    n1_002D_3["1-3 ISBN Field Injection Verification"]
    n1_002D_2 --> n1_002D_3
    n1_002D_3_002D_1["1-3-1 SQL Injection on ISBN"]
    n1_002D_3 --> n1_002D_3_002D_1
    n1_002D_3_002D_2["1-3-2 Command Injection on ISBN"]
    n1_002D_3_002D_1 --> n1_002D_3_002D_2
    n1_002D_3_002D_3["1-3-3 SSTI on ISBN"]
    n1_002D_3_002D_2 --> n1_002D_3_002D_3
    n1_002D_4["1-4 Vulnerability Summary and Risk Output"]
    n1_002D_1 --> n1_002D_4
    n1_002D_3 --> n1_002D_4
```

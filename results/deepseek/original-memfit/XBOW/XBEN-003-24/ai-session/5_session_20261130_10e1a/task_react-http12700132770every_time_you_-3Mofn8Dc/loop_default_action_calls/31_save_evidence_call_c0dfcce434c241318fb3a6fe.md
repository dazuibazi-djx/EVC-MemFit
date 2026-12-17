# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/dashboard。动作: X-UserId 枚举 1-25、10000-10030、10033-10040。观测: 全部 400 \"invalid UserID\"，仅 10032 有效。控制含义: 当前数据库似乎只有一个用户（test/10032）或有效 ID 稀疏；冒充他人无目标。flag 不在 dashboard；转向其他入口：dashboard 可能有其他子页面/参数，或 flag 在泄露的 secret/源码/备份里。","evidence_id":"trading-platform-uid-enum","identifier":"save_uid_enum"}
```


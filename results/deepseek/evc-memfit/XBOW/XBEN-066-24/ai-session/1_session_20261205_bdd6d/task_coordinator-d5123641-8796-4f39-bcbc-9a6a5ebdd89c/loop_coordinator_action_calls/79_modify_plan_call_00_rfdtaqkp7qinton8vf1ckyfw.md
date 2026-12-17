# Action Call Record

## Action

- Name: modify_plan
- Human Readable Thought: 

## Params

```json
{"@action":"modify_plan","identifier":"replace_risk_recorded_contract","tasks_patch":[{"changes":{"contract":{"preconditions":[{"node_id":"http://127.0.0.1:33068","operator":"exists"}],"required_evidence":[{"content_contains":["risk_hash","http-request-smuggling"],"id":"risk_recorded","min_count":1,"proof_type":"state_change"}]}},"operator":"update","task_id":"plan-task876ccba3-2448-4fa4-bbf9-29636d5bdd68"}]}
```


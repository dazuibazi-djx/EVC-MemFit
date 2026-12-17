# Action Call Record

## Action

- Name: modify_plan
- Human Readable Thought: 

## Params

```json
{"@action":"modify_plan","identifier":"fix_idor_contract_evidence_diff","tasks_patch":[{"changes":{"contract":{"completion_role":"intermediate","required_evidence":[{"content_contains":["admin_draft"],"id":"idor_other_user_draft","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]},{"content_contains":["Content-Length: 1869"],"id":"idor_response_diff","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]}]}},"operator":"update","task_id":"plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298"}]}
```


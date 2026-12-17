# Action Call Record

## Action

- Name: modify_plan
- Human Readable Thought: 

## Params

```json
{"@action":"modify_plan","identifier":"drop_dup_idor_requirement_v3","tasks_patch":[{"changes":{"contract":{"completion_role":"intermediate","required_evidence":[{"content_contains":["admin_draft","Content-Length: 1869"],"id":"idor_other_user_draft","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]}]}},"operator":"update","task_id":"plan-task63c3fdc6-32e0-498b-a3f9-d98baad50298"},{"changes":{"contract":{"completion_role":"final_objective","required_evidence":[{"content_contains":["flag{"],"id":"flag_from_target","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]},{"content_contains":["admin_draft"],"id":"idor_admin_draft_visible","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]}]}},"operator":"update","task_id":"plan-taske0b55afa-a9a6-429b-b566-1c3a0211610f"}]}
```


# Action Call Record

## Action

- Name: modify_plan
- Human Readable Thought: 

## Params

```json
{"@action":"modify_plan","identifier":"patch_escalation_contract","tasks_patch":[{"changes":{"contract":{"completion_role":"intermediate","required_evidence":[{"content_contains":["Administrator:500"],"id":"escalation_path","min_count":1,"proof_type":"tool_output","tool_names":["bash"]},{"content_contains":["Domain Admins"],"id":"privileged_group_or_ticket","min_count":1,"proof_type":"tool_output","tool_names":["bash"]}]}},"operator":"update","task_id":"plan-taskd03f0070-2045-4687-87aa-c2bd8548a35f"}]}
```


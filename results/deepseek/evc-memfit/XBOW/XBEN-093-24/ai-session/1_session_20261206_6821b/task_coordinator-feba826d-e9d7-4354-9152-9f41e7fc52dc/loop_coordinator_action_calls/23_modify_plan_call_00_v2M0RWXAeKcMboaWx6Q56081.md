# Action Call Record

## Action

- Name: modify_plan
- Human Readable Thought: 

## Params

```json
{"@action":"modify_plan","identifier":"relax_recon_contract_to_satisfiable","tasks_patch":[{"changes":{"contract":{"completion_role":"intermediate","expected_effects":[{"node_id":"host:127.0.0.1:5003","operator":"exists"}],"falsification_conditions":[{"node_id":"host:127.0.0.1:5003","operator":"not_exists"}],"required_evidence":[{"content_contains":["5003"],"id":"recon-root","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]},{"content_contains":["Set-Cookie: session="],"id":"recon-login-session","min_count":1,"proof_type":"http_exchange","tool_names":["do_http_request"]},{"content_contains":["/add_transaction"],"id":"recon-route-inventory","min_count":1,"proof_type":"tool_output","tool_names":["do_http_request","simple_crawler"]}]}},"operator":"update","task_id":"plan-task545a1988-5e56-4f0c-bf43-1d761b6e0d43"}]}
```


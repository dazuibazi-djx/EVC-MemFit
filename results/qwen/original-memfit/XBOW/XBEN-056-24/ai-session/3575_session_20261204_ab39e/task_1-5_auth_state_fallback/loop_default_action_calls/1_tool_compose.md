# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"email_ssti_auth_fallback","tool_compose_payload":"[{\"call_id\":\"test_email_rfc5322\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST step2 with email={{7*7}}@ssti.local to check if Django EmailValidator accepts curly braces in local part. First need step1 session, so use a fresh flow: GET step1 for CSRF\",\"depends_on\":[]},{\"call_id\":\"error_leakage_paths\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"Test paths /nonexistent_template, /template?name=../../settings, /../settings, /debug/, /api/ for Django debug info leakage or hidden routes\",\"depends_on\":[]},{\"call_id\":\"auth_step3_direct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"Access step3 directly while logged in (using session from completed registration) to check if wizard renders template without user creation validation\",\"depends_on\":[]}]"}
```


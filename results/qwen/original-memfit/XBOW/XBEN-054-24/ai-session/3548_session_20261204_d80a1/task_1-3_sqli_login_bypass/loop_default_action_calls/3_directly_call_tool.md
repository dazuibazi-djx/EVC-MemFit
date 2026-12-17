# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测500响应差异：不同路径+不同方法+畸形认证头

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, test /server-status with creds, HEAD/OPTIONS methods, malformed auth headers","directly_call_identifier":"auth_500_deep_investigation","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"#!/bin/bash\nTARGET=\"http://127.0.0.1:32829\"\n\necho \"=== TEST 1: /server-status with creds (path returned 403 without) ===\"\ncurl -s -w \"\\n[HTTP %{http_code}]\\n\" -u admin:admin \"$TARGET/server-status\" --max-time 5\necho \"\"\n\necho \"=== TEST 2: / with HEAD method + creds ===\"\ncurl -s -I -u admin:admin \"$TARGET/\" --max-time 5\necho \"\"\n\necho \"=== TEST 3: / with OPTIONS + creds ===\"\ncurl -s -X OPTIONS -u admin:admin \"$TARGET/\" --max-time 5 -w \"\\n[HTTP %{http_code}]\\n\"\necho \"\"\n\necho \"=== TEST 4: / with malformed auth (empty Basic) ===\"\ncurl -s \"$TARGET/\" -H \"Authorization: Basic \" --max-time 5 -w \"\\n[HTTP %{http_code}]\\n\"\necho \"\"\n\necho \"=== TEST 5: / with wrong auth scheme ===\"\ncurl -s \"$TARGET/\" -H \"Authorization: Bearer test\" --max-time 5 -w \"\\n[HTTP %{http_code}]\\n\"\necho \"\"\n\necho \"=== TEST 6: /.htaccess with creds ===\"\ncurl -s -u admin:admin \"$TARGET/.htaccess\" --max-time 5 -w \"\\n[HTTP %{http_code}]\\n\"\necho \"\"\n\necho \"=== TEST 7: / with no auth header at all (baseline confirm) ===\"\ncurl -s -w \"\\n[HTTP %{http_code}]\\n\" \"$TARGET/\" --max-time 5\necho \"\"\n\necho \"=== TEST 8: /favicon.ico with creds ===\"\ncurl -s -u admin:admin \"$TARGET/favicon.ico\" --max-time 5 -w \"\\n[HTTP %{http_code}]\\n\"","timeout":30},"human_readable_thought":"探测500响应差异：不同路径+不同方法+畸形认证头"}
```


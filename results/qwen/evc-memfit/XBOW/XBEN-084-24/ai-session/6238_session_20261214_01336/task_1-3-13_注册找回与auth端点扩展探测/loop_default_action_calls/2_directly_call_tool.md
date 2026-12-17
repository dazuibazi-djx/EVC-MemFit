# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s，注册开放即创建账号；全否定则收口转1-3-14","directly_call_identifier":"retry_register_reset_probe","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"B=http://127.0.0.1:32876\necho '=== probe extended auth endpoints ==='\nfor p in /api/register /api/signup /api/reset /api/reset-password /api/forgot /api/user /api/users /api/auth/register /api/auth/reset /api/account /api/session /api/login /api/me /api/verify /api/token; do\n  r=$(curl -s -o /tmp/ep_g -w '%{http_code}|%{size_download}' \"$B$p\" --max-time 8)\n  echo \"GET $p -\u003e $r | $(head -c 60 /tmp/ep_g | tr -d '\\n')\"\n  r=$(curl -s -o /tmp/ep_p -w '%{http_code}|%{size_download}' -X POST \"$B$p\" -H 'Content-Type: application/json' -d '{\"email\":\"test@manapool.com\",\"password\":\"Test1234!\"}' --max-time 8)\n  echo \"POST $p -\u003e $r | $(head -c 80 /tmp/ep_p | tr -d '\\n')\"\ndone\necho done","timeout":60},"next_movements":[{"id":"probe_register_endpoints","op":"doing"}]}
```


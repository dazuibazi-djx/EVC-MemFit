# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"echo '=== internet check ==='; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' https://wordpress.org/ ; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' https://raw.githubusercontent.com/ ; echo '=== cf7 rest ==='; curl -s -m 8 -o /dev/null -w '%{http_code}\\n' 'http://127.0.0.1:32943/index.php/wp-json/contact-form-7/v1/contact-forms/680/feedback'; echo '=== admin-ajax ==='; curl -s -m 8 -w '\\nHTTP %{http_code}\\n' 'http://127.0.0.1:32943/wp-admin/admin-ajax.php?action=heartbeat' | head -5","identifier":"probe_net_cf7","timeout":40},"identifier":"probe_net_cf7"}
```


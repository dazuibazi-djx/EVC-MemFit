# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for p in wifi_settings admin_panel; do echo \"=== /$p ===\"; curl -s -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/$p | grep -oE '\u003c(a|form|input|h\\d|title)[^\u003e]*|\u003ctitle\u003e[^\u003c]*|name=\"[^\"]*\"' | head -25; echo; curl -s -o /dev/null -w 'code=%{http_code} size=%{size_download}\\n' -b /tmp/hrs_cookies.txt http://127.0.0.1:32862/$p; done"},"identifier":"probe_wifi_admin_pages"}
```


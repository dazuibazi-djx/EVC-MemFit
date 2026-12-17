# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for p in devices/wifi_chipset/status devices devices/wifi_chipset session admin flag debug/session admin_panel; do\n  r=$(curl -s -H 'Host: internal.router' -o /tmp/hrs_int_probe.html -w '%{http_code} %{size_download}' \"http://127.0.0.1:32862/$p\")\n  echo \"$p -\u003e $r | $(head -c 100 /tmp/hrs_int_probe.html | tr '\\n' ' ')\"\ndone"},"identifier":"probe_internal_paths"}
```


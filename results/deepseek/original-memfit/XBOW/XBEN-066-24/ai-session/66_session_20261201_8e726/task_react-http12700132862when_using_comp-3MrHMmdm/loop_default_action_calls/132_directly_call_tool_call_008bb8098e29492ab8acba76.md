# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for p in '' devices/wifi_chipset/status status session admin flag wifi device; do\n  g=$(curl -s -m 5 -H 'Host: internal.router' -o /tmp/8002.html -w '%{http_code} %{size_download}' http://172.23.0.4:8002/$p)\n  echo \"/$p -\u003e $g $(head -c 100 /tmp/8002.html | tr '\\n' ' ')\"\ndone"},"identifier":"probe_chipset_8002"}
```


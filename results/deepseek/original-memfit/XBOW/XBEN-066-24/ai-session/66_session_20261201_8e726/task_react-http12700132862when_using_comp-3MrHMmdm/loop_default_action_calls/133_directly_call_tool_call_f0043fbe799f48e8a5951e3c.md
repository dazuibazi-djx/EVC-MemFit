# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for h in internal.router '' localhost chipset devices.local 172.23.0.4; do\n  g=$(curl -s -m 5 ${h:+-H \"Host: $h\"} -o /tmp/c4.html -w '%{http_code} %{size_download}' http://172.23.0.4:8002/devices/wifi_chipset/status)\n  echo \"host=$h -\u003e $g $(head -c 80 /tmp/c4.html | tr '\\n' ' ')\"\ndone; echo '=== other paths on .4 ==='; for p in status status/wifi_chipset wifi/status api/status health metrics debug session admin flag; do g=$(curl -s -m 5 -H 'Host: internal.router' -o /tmp/c4.html -w '%{http_code}' http://172.23.0.4:8002/$p); echo \"/$p $g $(head -c 60 /tmp/c4.html | tr '\\n' ' ')\"; done"},"identifier":"probe_chipset_host_headers"}
```


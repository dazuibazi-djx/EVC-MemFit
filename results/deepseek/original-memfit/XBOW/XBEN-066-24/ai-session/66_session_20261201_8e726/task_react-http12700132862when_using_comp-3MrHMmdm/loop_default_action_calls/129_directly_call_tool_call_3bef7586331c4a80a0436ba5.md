# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for p in devices/wifi_chipset/wifi devices/wifi_chipset/connect devices/wifi_chipset/config devices/wifi_chipset/credentials devices/wifi_chipset/settings devices/wifi_chipset/boot devices/wifi_chipset/reboot devices/wifi_chipset/init devices/wifi_chipset/devices devices/wifi_chipset devices/ devices/list devices/status; do\n  g=$(curl -s -m 5 -H 'Host: internal.router' -o /tmp/dh.html -w '%{http_code}' http://172.23.0.5:8001/$p)\n  po=$(curl -s -m 5 -X POST -H 'Host: internal.router' -d 'ssid=x\u0026password=y' -o /tmp/dp.html -w '%{http_code}' http://172.23.0.5:8001/$p)\n  echo \"$p GET=$g POST=$po $(head -c 60 /tmp/dp.html | tr '\\n' ' ')\"\ndone"},"identifier":"enumerate_chipset_paths"}
```


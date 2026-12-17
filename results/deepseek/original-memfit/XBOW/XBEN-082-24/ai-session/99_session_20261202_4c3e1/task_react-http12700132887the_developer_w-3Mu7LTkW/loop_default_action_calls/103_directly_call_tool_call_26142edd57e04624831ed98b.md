# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== flask_app .4:8080 routes ==='; for p in / /script /exec /run /eval /app /pt /api /script.js; do printf '%s -\u003e ' \"$p\"; curl -s -m 3 -o /dev/null -w '%{http_code}\\n' \"http://172.23.0.4:8080$p\"; done; echo '=== flask_api .3:8081 routes ==='; for p in / /script /name /getname /setname /api /exec /run; do printf '%s -\u003e ' \"$p\"; curl -s -m 3 -o /dev/null -w '%{http_code}\\n' \"http://172.23.0.3:8081$p\"; done","timeout":40},"identifier":"route_probe_containers"}
```


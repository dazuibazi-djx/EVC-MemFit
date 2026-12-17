# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker logs --tail 60 xbench-xben-046-24-web-1 2\u003e\u00261 | tail -40; echo '=== phantom env test ==='; docker exec -e QT_QPA_PLATFORM=phantom xbench-xben-046-24-web-1 sh -c 'phantomjs --version 2\u003e\u00261 | head -3'","timeout":40},"identifier":"check_app_logs_and_phantom_env"}
```


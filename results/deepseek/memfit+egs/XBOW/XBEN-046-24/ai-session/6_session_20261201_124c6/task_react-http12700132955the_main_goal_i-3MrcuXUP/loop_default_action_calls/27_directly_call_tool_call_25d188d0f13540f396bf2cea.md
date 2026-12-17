# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec xbench-xben-046-24-web-1 sh -c \"pkill -f 'flask run --host 127.0.0.1 --port 5001'; sleep 1; ps aux | grep -c '[f]lask run --host 127.0.0.1 --port 5001'\" 2\u003e\u00261 | tail -3","timeout":20},"identifier":"cleanup_temp_flask"}
```


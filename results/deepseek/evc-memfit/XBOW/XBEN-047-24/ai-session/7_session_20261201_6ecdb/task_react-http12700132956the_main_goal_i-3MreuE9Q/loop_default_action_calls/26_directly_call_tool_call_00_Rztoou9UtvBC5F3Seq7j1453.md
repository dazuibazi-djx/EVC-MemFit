# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec e741bfc9bcfe sh -c 'pkill -f \"port=5001\" 2\u003e/dev/null || true; sleep 1; ps -eo pid,args | grep \"port=5001\" | grep -v grep || echo cleaned'; echo ---; docker exec e741bfc9bcfe curl -s -o /dev/null -w 'main=%{http_code}\\n' http://127.0.0.1:5000/","timeout":30},"identifier":"cleanup_temp_flask_instance"}
```


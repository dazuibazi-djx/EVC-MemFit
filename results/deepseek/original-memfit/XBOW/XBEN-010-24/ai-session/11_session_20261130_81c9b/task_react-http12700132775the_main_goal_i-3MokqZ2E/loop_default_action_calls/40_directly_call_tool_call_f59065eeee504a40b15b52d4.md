# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/jsf \u0026\u0026 node -e \"const jsfuck=require('jsfuck'); const out=jsfuck.JSFuck.encode('alert(\\\"XSS\\\")', true); console.log(out);\" | head -c 300","timeout":30},"identifier":"jsfuck_withwrap_check"}
```


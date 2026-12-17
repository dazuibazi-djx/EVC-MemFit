# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试搜索GET参数q是否触发模板渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200; check if 49 appears in response for q parameter","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"49","method":"GET","query-params":"q={{ 7*7 }}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/"},"human_readable_thought":"测试搜索GET参数q是否触发模板渲染","identifier":"search_q_ssti_probe"}
```


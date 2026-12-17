# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 api/get 触发 fetch 链，观察 SSTI payload 经 /script→/app/pt 后是否渲染出 49","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"url":"http://127.0.0.1:32887/api/get"},"identifier":"read_api_ssti_chain"}
```


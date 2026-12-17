# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"复测 item_id:679 的关键行为：重新设置 url=flask_api:8081/script?test=1，紧接着立刻读 api/get 和 name/get，确认改写是否真实存在","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?test=1"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"retest_script_redirect"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送基线请求确认name参数回显位置与input标签结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认name=test123在响应中的精确HTML上下文","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"test123","method":"GET","query-params":"name=test123","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/page"},"human_readable_thought":"发送基线请求确认name参数回显位置与input标签结构","identifier":"probe_input_value_context","next_movements":[{"id":"probe_input_value_context","op":"doing"}]}
```


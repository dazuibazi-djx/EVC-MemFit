# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: SSTI探测GET页面query参数反射，/login已确认JSON不渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 测试GET页面是否将query参数经过Jinja2渲染输出49","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":6,"max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"SSTI探测GET页面query参数反射，/login已确认JSON不渲染","identifier":"ssti_get_page_query_params"}
```


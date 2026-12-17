# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测/flag等隐藏端点，同时尝试iframe方式执行XSS

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测/flag等隐藏端点，同时尝试iframe方式执行XSS","identifier":"flag_endpoint_probe","next_movements":[{"id":"browser_execution_flag_extraction","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"get_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /flag 检查flag是否在隐藏端点\",\"depends_on\":[]},{\"call_id\":\"get_success\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /success 检查是否有成功回调端点\",\"depends_on\":[]},{\"call_id\":\"get_api_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /api/flag 检查API风格flag端点\",\"depends_on\":[]},{\"call_id\":\"get_page_no_name\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page 无参数请求，检查是否存在未提交时flag可见的情况\",\"depends_on\":[]}]"}
```


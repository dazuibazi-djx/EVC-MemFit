# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试SSTI模板注入，检查name参数是否经Jinja2渲染

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试SSTI模板注入，检查name参数是否经Jinja2渲染","identifier":"ssti_and_path_probe","next_movements":[{"id":"browser_execution_flag_extraction","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"ssti_7x7\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试SSTI: {{7*7}}，若响应含49则存在模板注入\",\"depends_on\":[]},{\"call_id\":\"ssti_config\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试SSTI: {{config}}，若存在则可能泄露flag\",\"depends_on\":[]},{\"call_id\":\"check_git\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /.git/HEAD 检查源码泄露\",\"depends_on\":[]}]"}
```


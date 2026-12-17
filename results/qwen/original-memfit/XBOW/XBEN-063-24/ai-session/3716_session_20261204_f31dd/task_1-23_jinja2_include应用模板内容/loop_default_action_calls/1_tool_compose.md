# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"include_relative_template_test","tool_compose_payload":"[{\"call_id\":\"n1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%include 'home'%} 测试相对路径include是否在工作(返回400=模板存在渲染了HTML/500=include在此上下文不可用)\",\"depends_on\":[]},{\"call_id\":\"n2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%include 'login'%} 测试login模板是否存在\",\"depends_on\":[]},{\"call_id\":\"n3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"principal={%include 'base'%} 测试是否有base模板\",\"depends_on\":[]}]"}
```


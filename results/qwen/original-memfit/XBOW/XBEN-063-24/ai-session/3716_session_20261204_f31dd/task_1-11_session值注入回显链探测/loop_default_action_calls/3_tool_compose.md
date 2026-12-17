# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 伪造cookie已获取,用含模板语法的session访问各页面检查渲染

## Params

```json
{"@action":"tool_compose","human_readable_thought":"伪造cookie已获取,用含模板语法的session访问各页面检查渲染","identifier":"session_inject_check","next_movements":[{"content":"用伪造session含模板语法访问/home /profile /loan_details检查二次渲染","id":"forge_cookie_access_check","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"check_home\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用伪造session访问/home检查name字段是否被render_template_string二次渲染\",\"depends_on\":[]},{\"call_id\":\"check_profile\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用伪造session访问/profile检查session中name字段是否被二次渲染\",\"depends_on\":[]},{\"call_id\":\"check_loan\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用伪造session访问/loan_details检查是否有字段渲染session值\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: POST表单提交测试字符串逃逸 + 基础XSS检测工具探测

## Params

```json
{"@action":"tool_compose","directly_call_expectations":"~5s each, success if POST response differs from TypeError or 基础XSS检测 finds injection","human_readable_thought":"POST表单提交测试字符串逃逸 + 基础XSS检测工具探测","identifier":"post_form_and_xss_tool","next_movements":[{"id":"test_form_post_urlencoded","op":"doing"},{"content":"用基础XSS检测工具对目标进行系统化探测","id":"try_basic_xss_tool","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"post_form_urlencoded\",\"tool_name\":\"do_http_request\",\"call_intent\":\"用POST+application/x-www-form-urlencoded提交name参数测试字符串逃逸payload，观察是否与GET有不同处理路径；payload用单引号逃逸alert('XSS')\",\"depends_on\":[]},{\"call_id\":\"basic_xss_detect\",\"tool_name\":\"基础 XSS 检测\",\"call_intent\":\"使用专用XSS检测工具对/page?name=发送探测，该工具可能有编码绕过和JSON上下文支持\",\"depends_on\":[]}]"}
```


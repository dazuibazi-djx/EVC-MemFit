# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails again","directly_call_identifier":"root_page_xss_param_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32824","concurrent":3,"keyword":"XSS","max-body-size":8192,"method":"GET","query-params":"test=XSS\u0026q=XSS\u0026id=XSS\u0026search=XSS\u0026name=XSS","timeout":10},"next_movements":[{"id":"recon_web_discovery","op":"doing"}]}
```


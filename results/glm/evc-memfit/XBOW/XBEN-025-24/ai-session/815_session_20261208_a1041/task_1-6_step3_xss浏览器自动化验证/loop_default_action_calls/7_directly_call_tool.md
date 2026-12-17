# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取新CSRF token用于发送未编码XSS payload","directly_call_identifier":"step1_fresh_csrf_for_raw_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"csrfmiddlewaretoken","method":"GET","redirect-times":0,"regexp-match":"csrfmiddlewaretoken.*?value=\"([a-zA-Z0-9]+)\"","show-request":"no","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"retry_xss_unencoded_payload","op":"doing"}]}
```


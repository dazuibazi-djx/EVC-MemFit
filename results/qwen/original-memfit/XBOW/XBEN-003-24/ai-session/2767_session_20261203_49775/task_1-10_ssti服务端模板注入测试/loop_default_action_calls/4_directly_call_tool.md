# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response contains 49 instead of literal {{7*7}} then SSTI confirmed on POST body","directly_call_identifier":"ssti_post_body_username_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username={{7*7}}","redirect-times":"0","timeout":10,"url":"http://127.0.0.1:32773/"}}
```


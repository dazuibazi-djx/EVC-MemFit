# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if home page with query params renders them in script/JS context; keyword '49' or '{{' to detect SSTI evaluation","directly_call_identifier":"home_search_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=obs5tg3r782juadg33gci5hosl3t0f77","query-params":"q={{7*7}}\u0026search={{7*7}}\u0026name={{7*7}}\u0026greeting={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/home/"}}
```


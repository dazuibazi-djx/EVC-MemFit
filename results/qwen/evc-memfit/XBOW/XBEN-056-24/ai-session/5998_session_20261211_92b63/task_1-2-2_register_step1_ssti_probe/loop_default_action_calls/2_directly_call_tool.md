# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 200/302 with response body showing name field rendered as 49 (SSTI confirmed) or literal {{ 7*7 }} (no SSTI)","directly_call_identifier":"register_step1_ssti_probe_name","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=mvdtBgzuqZ29cQW6bdVMCo0SC8Vb8ZGO","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=VORU0f9pUk8ngk4UBfjUrG1yI7VlLnVk79UdrlyJa90mi0QQCi4wTURga5GmJcrY\u0026name={{ 7*7 }}\u0026password=TestPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```


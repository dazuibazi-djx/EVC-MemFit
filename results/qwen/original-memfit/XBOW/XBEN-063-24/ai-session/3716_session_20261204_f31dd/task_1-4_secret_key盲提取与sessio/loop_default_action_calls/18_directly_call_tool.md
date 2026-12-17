# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s; if /home shows flag data for uid=3 then done; otherwise close task 1-4 with negative finding","directly_call_identifier":"test_uid3_home_and_ssti_env","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjozfQ.aqTcdw.4CDUXzUsIExvzrdrSVHkK7jepfc","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32848/home"}}
```


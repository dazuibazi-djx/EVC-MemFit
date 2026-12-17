# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to further header permutations if 200 OK","directly_call_identifier":"test_x_forwarded_user_id_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asnRZg.ShOkx80s8IEU7dwZIOTJ1tYhqjU\nX-Forwarded-User-ID: 10033","method":"GET","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32788/dashboard"},"next_movements":[{"id":"inject_x_forwarded_user_id_header","op":"doing"}],"server_name":"default"}
```


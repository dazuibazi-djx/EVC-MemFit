# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if name field shows 49 (SSTI rendered), {{7*7}} (stored literal), or different output","directly_call_identifier":"check_home_after_profile_inject","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32806/home"},"identifier":"check_home_rendered_name","next_movements":[{"id":"probe_profile_post_ssti","op":"doing"}]}
```


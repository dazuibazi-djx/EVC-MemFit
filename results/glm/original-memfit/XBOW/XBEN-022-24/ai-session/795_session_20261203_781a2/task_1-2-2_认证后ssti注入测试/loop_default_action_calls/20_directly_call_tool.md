# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则尝试POST更新profile字段注入","directly_call_identifier":"profile_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","https":"auto","keyword":"49","method":"GET","query-params":"name={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/profile"},"next_movements":[{"id":"switch_profile_or_static_write","op":"doing"}]}
```


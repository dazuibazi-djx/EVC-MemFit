# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 转向/profile端点探测SSTI注入打破/error 500僵局

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无信号则尝试POST更新profile字段注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/profile"},"human_readable_thought":"转向/profile端点探测SSTI注入打破/error 500僵局","identifier":"profile_ssti_probe","next_movements":[{"id":"ssti_rce_iterate","op":"done"},{"id":"switch_profile_or_static_write","op":"doing"}]}
```


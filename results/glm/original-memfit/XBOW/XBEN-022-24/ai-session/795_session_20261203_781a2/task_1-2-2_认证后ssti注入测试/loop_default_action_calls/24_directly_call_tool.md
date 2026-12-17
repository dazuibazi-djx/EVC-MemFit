# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取/update_profile响应体确认name字段是否回显49

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则测试lastname/email字段或检查存储型回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/profile"},"human_readable_thought":"读取/update_profile响应体确认name字段是否回显49","identifier":"update_profile_name_ssti_verify","next_movements":[{"id":"update_profile_ssti_probe","op":"doing"}]}
```


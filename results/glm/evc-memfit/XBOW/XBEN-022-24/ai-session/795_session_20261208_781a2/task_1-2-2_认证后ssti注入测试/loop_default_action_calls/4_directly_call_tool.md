# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用合法模板名验证error_type是否回显渲染结果

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无回显则测试payload注入与对象枚举","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","query-params":"error_type={{7*7}}\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"用合法模板名验证error_type是否回显渲染结果","identifier":"error_type_ssti_confirm","next_movements":[{"id":"auth_ssti_test","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 上传MRO枚举模板到static目录用于后续include触发","directly_call_identifier":"upload_mro_subclasses_template","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----MroEnumBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"next_movements":[{"content":"构造并验证 Jinja SSTI payload，提取 flag","id":"ssti_exploit_flag","op":"doing"}]}
```


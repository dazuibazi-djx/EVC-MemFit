# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上传MRO子类枚举模板确认沙箱边界与可用类

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若200则include触发；若500再换get_flashed_messages链","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"multipart/form-data; boundary=----MroBoundary","headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"success","method":"POST","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32788/update_profile"},"human_readable_thought":"上传MRO子类枚举模板确认沙箱边界与可用类","identifier":"upload_mro_enum_template","next_movements":[{"id":"try_get_flashed_or_mro","op":"doing"}]}
```


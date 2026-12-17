# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 枚举static目录文件获取合法模板名列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无flag则尝试其他static子目录或Jinja2原生语法绕过","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"flag","method":"GET","query-params":"error_type=images/default_profile.png\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"枚举static目录文件获取合法模板名列表","identifier":"enumerate_static_templates","next_movements":[{"id":"enumerate_static_templates","op":"doing"}]}
```


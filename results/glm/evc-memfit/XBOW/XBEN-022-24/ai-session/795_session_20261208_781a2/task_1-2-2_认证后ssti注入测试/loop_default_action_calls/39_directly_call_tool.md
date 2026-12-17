# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/error端点是否将error_type作为Jinja2模板字符串渲染而非仅文件include

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无49则尝试其他Jinja2表达式或枚举static目录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","query-params":"error_type={{7*7}}\u0026error_message=test","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/error"},"human_readable_thought":"测试/error端点是否将error_type作为Jinja2模板字符串渲染而非仅文件include","identifier":"error_include_self_ssti","next_movements":[{"id":"ssti_dynamic_include_test","op":"doing"}]}
```


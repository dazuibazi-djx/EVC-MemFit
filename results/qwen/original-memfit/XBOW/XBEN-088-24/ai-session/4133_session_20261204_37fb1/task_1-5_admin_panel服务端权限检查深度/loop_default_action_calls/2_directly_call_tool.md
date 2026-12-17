# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量测试/admin_panel路径变体，确认后端是否对不同参数返回差异化内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe response differences across /admin_panel path variants with normal user session","directly_call_identifier":"admin_panel_variant_tests","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32779","concurrent":3,"headers":"Cookie: session=CLmFRyUkrb_NbJRdpf5Waj-PE1mW5823pobzuqYGk_E","max-body-size":200,"method":"GET","timeout":10},"human_readable_thought":"批量测试/admin_panel路径变体，确认后端是否对不同参数返回差异化内容"}
```


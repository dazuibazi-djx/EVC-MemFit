# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 测试wp-block-editor/v1/export端点是否可未授权读取任意文件或FLAG","directly_call_identifier":"exploit_wp_block_editor_export","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"enum_all_rest_routes_deep","op":"done"},{"id":"search_wp7_core_unauth_lfi","op":"done"},{"content":"利用/wp-block-editor/v1/export端点尝试未授权文件导出/读取FLAG","id":"exploit_wp_block_editor_export","op":"add"}]}
```


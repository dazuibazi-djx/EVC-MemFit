# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 从/contact响应中提取CF7 AJAX action名称以枚举未授权端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 提取所有wpcf7相关AJAX action用于后续fuzz","directly_call_tool_name":"grep","directly_call_tool_params":{"context-buffer":30,"limit":50,"output-mode":"content","path":"/home/djx/yakit-projects/temp/http-response-3112679048.txt","pattern":"action[\"':=]+[\"']?(wpcf7_[a-z_]+)|wpcf7\\.ajax|admin-ajax\\.php\\?action=","pattern-mode":"regexp"},"human_readable_thought":"从/contact响应中提取CF7 AJAX action名称以枚举未授权端点","identifier":"grep_wpcf7_ajax_actions","next_movements":[{"id":"fuzz_wpcf7_ajax_handlers","op":"doing"}]}
```


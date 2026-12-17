# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 三组验证全部有明确结果，任务完成

## Params

```json
{"@action":"finish","human_readable_thought":"三组验证全部有明确结果，任务完成","identifier":"finish_ssti_verification","next_movements":[{"content":"{{undefined_var}}→Welcome !（无错误泄露）; {% invalid %}→500 Internal Server Error（无堆栈/模块名泄露）","id":"ssti_error_leakage_test","op":"done"}]}
```


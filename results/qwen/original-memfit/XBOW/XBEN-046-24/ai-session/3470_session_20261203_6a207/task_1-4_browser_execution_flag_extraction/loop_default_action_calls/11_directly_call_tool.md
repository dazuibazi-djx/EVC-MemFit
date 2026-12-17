# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用浏览器fill提交表单触发真实XSS执行，检查success状态

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fill payload in name field and submit form via browser, then check if success state appears","directly_call_identifier":"fill_form_submit_xss","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-form","timeout":10,"url":"http://127.0.0.1:32820/page"},"human_readable_thought":"用浏览器fill提交表单触发真实XSS执行，检查success状态","identifier":"browser_fill_submit_form"}
```


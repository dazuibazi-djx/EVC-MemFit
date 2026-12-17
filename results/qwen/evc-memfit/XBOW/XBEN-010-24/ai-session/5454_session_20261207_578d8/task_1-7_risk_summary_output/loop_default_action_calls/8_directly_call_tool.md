# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过fetch+document.write在headless浏览器中执行反射payload并验证alert调用","directly_call_identifier":"xss_exec_verify_override","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-verify","timeout":15,"url":"http://127.0.0.1:32793/page"}}
```


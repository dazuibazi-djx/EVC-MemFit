# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 无X server环境用headless模式验证alert是否触发并检查页面是否变为Success","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32833/page?name=x%22%20onerror%3Dalert\u0026lpar;'XSS'\u0026rpar;%20x%3D%22"},"identifier":"headless_browser_alert_verify"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 渲染login.php返回表单与脚本线索; 再失败则改用do_http_request抓取页面源码做静态审计","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"audit17","timeout":20,"url":"http://127.0.0.1:8080/login.php"},"identifier":"browser_retry_headless"}
```


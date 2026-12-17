# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查sku_system.php中Twig表达式是否被渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s返回，观察description列是否渲染为49","directly_call_identifier":"twig_ssti_check_system","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:8081/sku_system.php"},"human_readable_thought":"检查sku_system.php中Twig表达式是否被渲染","next_movements":[{"id":"twig_ssti_verify","op":"doing"}]}
```


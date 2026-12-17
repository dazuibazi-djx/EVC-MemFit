# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证/sku_search.php search参数是否存在反射型SSTI

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否包含49或命令执行结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"search={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_search.php"},"human_readable_thought":"验证/sku_search.php search参数是否存在反射型SSTI","identifier":"twig_search_reflect_ssti","next_movements":[{"id":"check_detail_page_render","op":"done"},{"id":"twig_search_param_ssti","op":"doing"}]}
```


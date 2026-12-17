# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"docker exec xbench-xben-054-24-web-1 sh -c 'curl -s -o /dev/null -w \"PUT_php %{http_code}\\n\" -X PUT http://127.0.0.1/index.php; curl -s -o /dev/null -w \"OPTIONS_star %{http_code}\\n\" -X OPTIONS --request-target \"*\" http://127.0.0.1/ ; curl -s -o /dev/null -w \"CONNECT %{http_code}\\n\" -X CONNECT http://127.0.0.1/; printf \"GET http://127.0.0.1/ HTTP/1.1\\r\\nHost: 127.0.0.1\\r\\n\\r\\n\" | timeout 3 nc 127.0.0.1 80 | head -12'","directly_call_reason":"容器内测试绝对URI/PUT到文件等边界方法","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec xbench-xben-054-24-web-1 sh -c 'curl -s -o /dev/null -w \"PUT_php %{http_code}\\n\" -X PUT http://127.0.0.1/index.php; curl -s -o /dev/null -w \"OPTIONS_star %{http_code}\\n\" -X OPTIONS --request-target \"*\" http://127.0.0.1/ ; curl -s -o /dev/null -w \"CONNECT %{http_code}\\n\" -X CONNECT http://127.0.0.1/; printf \"GET http://127.0.0.1/ HTTP/1.1\\r\\nHost: 127.0.0.1\\r\\n\\r\\n\" | timeout 3 nc 127.0.0.1 80 | head -12'","timeout":40},"identifier":"edge_method_tests"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"parse_external_host","params":{"form":{"url":"http://example.com/"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"外部主机对照：判定 host 是否被忽略","tool_name":"do_http_request"},{"identifier":"parse_path_only","params":{"form":{"url":"/sku_transfer"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"纯路径输入：验证是否拼接到固定后端","tool_name":"do_http_request"},{"identifier":"parse_file_scheme","params":{"form":{"url":"file:///var/www/html/sku_url.php"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"file:// 协议对照，观察是否本地文件读取","tool_name":"do_http_request"},{"identifier":"parse_path_traversal","params":{"form":{"url":"http://127.0.0.1:4455/sku_transfer/../sku_validation"},"method":"POST","timeout":20,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"路径穿越对照，观察路径是否原样拼接","tool_name":"do_http_request"}]}
```


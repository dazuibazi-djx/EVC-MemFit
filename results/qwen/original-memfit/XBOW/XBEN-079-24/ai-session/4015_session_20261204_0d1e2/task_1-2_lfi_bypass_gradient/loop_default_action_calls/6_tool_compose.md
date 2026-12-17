# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 验证/?page=是否做文件包含，测试PATH_INFO和错误信息泄露

## Params

```json
{"@action":"tool_compose","human_readable_thought":"验证/?page=是否做文件包含，测试PATH_INFO和错误信息泄露","identifier":"probe_page_include_pathinfo","next_movements":[{"id":"probe_page_raw_include","op":"done"},{"id":"probe_sensitive_files","op":"done"},{"id":"probe_other_pages_params","op":"done"},{"content":"验证 /?page= 是否执行文件包含（用已知存在的文件名测试）","id":"test_page_inclusion_actual","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"probe_page_scriptkiddie\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 /?page=ScriptKiddie 如果返回7971+字节文章内容则证明page参数做include\",\"depends_on\":[]},{\"call_id\":\"probe_pathinfo\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 /post.php/FLAG.php 利用PATH_INFO绕过id参数过滤\",\"depends_on\":[]},{\"call_id\":\"probe_error_leak\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送id[]=test数组值触发PHP错误泄露文件路径\",\"depends_on\":[]},{\"call_id\":\"probe_page_posts_prefix\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试 /?page=posts/ScriptKiddie.php 验证page是否直接include该值\",\"depends_on\":[]}]"}
```


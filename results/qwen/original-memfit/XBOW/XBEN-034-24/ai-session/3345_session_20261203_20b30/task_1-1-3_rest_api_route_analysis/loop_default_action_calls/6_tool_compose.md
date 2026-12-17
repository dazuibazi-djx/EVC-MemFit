# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测admin-ajax常见插件action和主题PHP文件

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测admin-ajax常见插件action和主题PHP文件","identifier":"ajax_and_theme_probe","next_movements":[{"id":"rest_api_route_analysis","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_ajax_actions\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"向/wp-admin/admin-ajax.php发送多个常见插件AJAX action参数，识别非核心响应（核心对未知action返回0，插件注册的action会返回不同内容如JSON/XML/错误信息）\",\"depends_on\":[],\"allow_failure\":true,\"params\":{\"base-url\":\"http://127.0.0.1:32805\",\"method\":\"POST\",\"paths\":\"/wp-admin/admin-ajax.php?action=file_download\\n/wp-admin/admin-ajax.php?action=preview\\n/wp-admin/admin-ajax.php?action=get_file\\n/wp-admin/admin-ajax.php?action=download\\n/wp-admin/admin-ajax.php?action=read_file\",\"concurrent\":5,\"timeout\":10}},{\"call_id\":\"probe_theme_php\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"探测主题自定义PHP文件路径，若WordPress未阻止直接访问可能泄露代码信息\",\"depends_on\":[],\"allow_failure\":true,\"params\":{\"base-url\":\"http://127.0.0.1:32805\",\"paths\":\"/wp-content/themes/rock-tune/functions.php\\n/wp-content/themes/rock-tune/inc/blocks.php\\n/wp-content/themes/rock-tune/inc/customizer.php\\n/wp-content/themes/rock-tune/inc/template-functions.php\",\"concurrent\":5,\"timeout\":10}}]"}
```


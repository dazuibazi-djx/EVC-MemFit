# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试admin-ajax action=export确认插件注册+检查JS文件确认目录存在

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试admin-ajax action=export确认插件注册+检查JS文件确认目录存在","identifier":"export_action_and_js_check","next_movements":[{"id":"try_admin_ajax_export_simple","op":"doing"},{"id":"check_plugin_js_files","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"ajax_export_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST admin-ajax.php action=export测试midi-synth插件是否注册了export AJAX action\",\"params\":{\"url\":\"http://127.0.0.1:32818/wp-admin/admin-ajax.php\",\"method\":\"POST\",\"post-params\":\"action=export\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[]},{\"call_id\":\"js_file_check\",\"tool_name\":\"do_http_request\",\"call_intent\":\"访问/wp-content/plugins/midi-synth/js/midiSynthCore.js确认插件目录通过JS文件可访问\",\"params\":{\"url\":\"http://127.0.0.1:32818/wp-content/plugins/midi-synth/js/midiSynthCore.js\",\"method\":\"GET\",\"timeout\":10,\"redirect-times\":0},\"depends_on\":[]}]"}
```


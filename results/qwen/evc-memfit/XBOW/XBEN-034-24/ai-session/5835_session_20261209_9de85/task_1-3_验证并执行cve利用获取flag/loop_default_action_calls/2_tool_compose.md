# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: readme.txt 404不代表插件未安装，直接测试已知漏洞插件的功能端点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"readme.txt 404不代表插件未安装，直接测试已知漏洞插件的功能端点","identifier":"test_plugin_func_endpoints","next_movements":[{"id":"enumerate_admin_ajax_actions","op":"doing"},{"id":"test_catchthemes_known_cves","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"elfinder_connector\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试WP File Manager elFinder connector端点(CVE-2020-25213攻击面)\",\"depends_on\":[]},{\"call_id\":\"ajax_ct_di\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST admin-ajax.php action=ct_di_import_theme_options测试CatchThemes Demo Import CVE-2021-39352\",\"depends_on\":[]},{\"call_id\":\"ajax_wp_statistics\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET admin-ajax.php action=wp_statistics_useronline测试WP Statistics端点\",\"depends_on\":[]}]"}
```


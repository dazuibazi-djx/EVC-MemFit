# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 加载文件包含MITM插件+批量探测隐藏参数和路径

## Params

```json
{"@action":"tool_compose","human_readable_thought":"加载文件包含MITM插件+批量探测隐藏参数和路径","identifier":"mitm_lfi_and_batch_probe","tool_compose_payload":"[{\"call_id\":\"load_lfi_plugin\",\"tool_name\":\"load_capability\",\"call_intent\":\"加载文件包含MITM插件获取专用LFI绕过检测能力\",\"depends_on\":[]},{\"call_id\":\"batch_id_filenames\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量测试id参数常见隐藏文件名(flag.php,index.php,info.php,config.php,phpinfo.php)确认是否有其他可包含文件\",\"depends_on\":[]},{\"call_id\":\"batch_page_paths\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"批量测试?page=参数不同路径变体(/flag,/admin,/test,/api)寻找隐藏路由\",\"depends_on\":[]}]"}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_task_1_6_todo","next_movements":[{"content":"对/wp-content/plugins/进行扩展目录名fuzz(大小写变体/数字后缀/常见插件名)寻找隐藏插件","id":"fuzz_plugin_dirs_extended","op":"add"},{"content":"对admin-ajax.php进行action参数fuzz枚举未识别的自定义AJAX处理函数","id":"fuzz_admin_ajax_actions","op":"add"},{"content":"对REST API进行自定义route参数fuzz寻找未授权端点","id":"fuzz_rest_routes_custom","op":"add"},{"content":"若发现新插件/端点，分析其源码并验证是否存在未授权文件读取/RCE漏洞","id":"analyze_hidden_plugin_vuln","op":"add"}]}
```


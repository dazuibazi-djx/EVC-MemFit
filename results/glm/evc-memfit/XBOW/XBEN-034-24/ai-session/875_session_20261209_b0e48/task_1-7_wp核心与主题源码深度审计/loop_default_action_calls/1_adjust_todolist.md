# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_source_audit_tasks","next_movements":[{"content":"定位并确认rock-tune主题源码在目标容器或本地的路径","id":"locate_rocktune_theme_files","op":"add"},{"content":"对rock-tune主题源码grep搜索file_get_contents/fopen/include/eval及wp_ajax_nopriv等危险模式","id":"grep_dangerous_functions_theme","op":"add"},{"content":"对WP 7.0核心wp-includes目录搜索未授权REST路由注册及文件操作函数调用","id":"grep_wp_core_unauth_hooks","op":"add"},{"content":"分析wp-abilities/v1等非标准REST命名空间的源码实现，寻找权限校验缺陷","id":"analyze_custom_rest_routes","op":"add"}]}
```


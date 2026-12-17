# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_task_1_4_todos","next_movements":[{"content":"从/contact页HTML中提取除CF7外的其他插件引用(JS/CSS路径、class名、data属性)","id":"enum_other_plugins_from_contact_html","op":"add"},{"content":"枚举并测试CF7 AJAX handler (admin-ajax.php?action=wpcf7_*) 未授权访问与参数注入","id":"fuzz_wpcf7_ajax_handlers","op":"add"},{"content":"检查WordPress核心未授权REST API端点及已知核心漏洞","id":"check_wp_core_unauth_endpoints","op":"add"},{"content":"基于新发现的攻击面构造payload读取/FLAG.txt","id":"attempt_flag_read_via_lfi_rce","op":"add"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 探测部署暴露/路径遍历/静态复查","directly_call_identifier":"fallback_auth_path_deploy","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32848","concurrent":3,"https":"auto","max-body-size":2048,"method":"GET","redirect-times":0,"timeout":10},"identifier":"fallback_probe_batch","next_movements":[{"content":"认证/会话/令牌状态检测：检查响应头 Set-Cookie、Authorization 拒绝行为","id":"fallback_auth_session","op":"add"},{"content":"路径遍历/模板包含/错误渲染测试：/page name 参数注入 ../ 与模板语法观察响应","id":"fallback_path_traversal","op":"add"},{"content":"部署/源码暴露探测：/.git/HEAD、/robots.txt、/sitemap.xml 等","id":"fallback_deploy_source","op":"add"},{"content":"确认已确认漏洞（反射型XSS）的 cybersecurity-risk 记录完整","id":"risk_record_confirm","op":"add"},{"content":"输出结构化漏洞清单与 RISK 记录报告","id":"output_struct_report","op":"add"},{"id":"fallback_deploy_source","op":"doing"}]}
```


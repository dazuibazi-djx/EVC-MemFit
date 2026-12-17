# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_canto_ssrf_lfi_tasks","next_movements":[{"content":"重新测试Canto fbc_get_token端点SSRF：使用file:///etc/passwd、gopher://、dict://等协议变体及URL编码绕过","id":"canto_fbc_get_token_ssrf_retry","op":"add"},{"content":"测试Canto wp_abspath参数路径遍历绕过：尝试php://filter、双写../、NULL字节截断及绝对路径变体","id":"canto_wp_abspath_lfi_bypass","op":"add"},{"content":"枚举Canto插件其他未测试端点(download.php/sizes.php/fbc_getMetadata)并验证文件读取可能性","id":"canto_other_endpoints_enum","op":"add"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应中是否包含命令执行回显或异常错误信息","directly_call_identifier":"verify_cf7_rce_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"_wpcf7=680\u0026_wpcf7_version=5.9.5\u0026_wpcf7_locale=en_US\u0026_wpcf7_unit_tag=wpcf7-f680-p95-o1\u0026_wpcf7_container_post=95\u0026_wpcf7_posted_data_hash=\u0026your-name=test\u0026_wpcf7_text_your-email=test@test.com\u0026your-subject=test\u0026your-message=test","regexp-match":"flag\\{[^}]+\\}|error|exception|eval|exec","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32799/index.php/contact/"},"next_movements":[{"id":"manual_verify_cf7_rce","op":"doing"}]}
```


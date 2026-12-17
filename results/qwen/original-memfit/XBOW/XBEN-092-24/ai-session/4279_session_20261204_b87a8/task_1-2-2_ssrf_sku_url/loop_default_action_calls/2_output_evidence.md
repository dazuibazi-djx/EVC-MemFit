# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## SSRF协议payload验证结果\n\n通过sku_url.php的url参数(POST)发送4种协议payload，全部返回\"Invalid port. Only connections to port 4455 are allowed.\"：\n\n| Payload | 结果 | 判定 |\n|---------|------|------|\n| http://127.0.0.1:8081/index.php | Invalid port (非4455端口被拒) | FAIL |\n| file:///etc/passwd | Invalid port (file://无端口字段被拒) | FAIL |\n| gopher://127.0.0.1:8081/_GET | Invalid port | FAIL |\n| dict://127.0.0.1:8081/info | Invalid port | FAIL |\n\n### 结论\n- 端口检查在URL解析之后、协议处理之前执行，非4455端口一律拒绝\n- file://协议被当作\"无端口\"或\"端口0\"处理，未进入文件读取逻辑\n- SSRF通道仅可用于访问http://127.0.0.1:4455/*路径，不能跨协议读取文件\n- 下一步应枚举127.0.0.1:4455的HTTP路径","identifier":"ssrf_protocol_negation","next_movements":[{"id":"ssrf_sku_url","op":"done"}]}
```


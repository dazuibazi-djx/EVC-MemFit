# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 提取成功\n\n**Flag**: `flag{736ec0da-d311-46ea-add6-605a4d1c1a9d}`\n\n## 完整利用链\n\n### 步骤 1: SSRF 发现内部服务\n- 入口: POST http://127.0.0.1:8081/sku_url.php, 参数 url=http://127.0.0.1:4455/\n- 结果: 发现 skumodel 内部服务, 三个端点 /sku_transfer, /sku_validation, /sku_process\n\n### 步骤 2: 端口扫描发现 PHP-FPM\n- 工具: bash curl 探测 172.18.0.2 端口\n- 结果: 端口 9000 开放, 确认为 PHP-FPM (X-Powered-By: PHP/7.4.33)\n\n### 步骤 3: FastCGI 协议直接连接 PHP-FPM\n- 目标: 172.18.0.2:9000\n- SCRIPT_FILENAME: /var/www/html/index.php (存在, 通过 security.limit_extensions)\n- PHP_VALUE: auto_prepend_file=/flag.txt\\ndisable_functions=none\\nopen_basedir=\n- 原理: PHP-FPM 的 security.limit_extensions 仅检查 SCRIPT_FILENAME 扩展名, 但 auto_prepend_file 通过 include 机制加载, 不受扩展名限制; /flag.txt 为纯文本, PHP include 时将其作为 HTML 直接输出\n\n### 步骤 4: 读取 flag\n- 响应体: `flag{736ec0da-d311-46ea-add6-605a4d1c1a9d}` 出现在 STDOUT 中\n\n## 漏洞列表\n\n1. **SSRF** - sku_url.php (POST url=), 限制端口 4455 但不限制 host\n2. **PHP-FPM 暴露** - 172.18.0.2:9000 可直接 TCP 连接, 无认证\n3. **FastCGI RCE/文件读取** - 通过 PHP_VALUE 注入 auto_prepend_file 读取任意文件","identifier":"flag_extracted_fcgi","next_movements":[{"content":"上报 PHP-FPM FastCGI 文件读取漏洞 RISK 记录","id":"report_fcgi_risk","op":"add"}]}
```


